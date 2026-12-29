package trilha

import (
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/emersonjoe/trilha/internal/assets"
)

// immutableCache is what a correctly versioned asset gets: the URL changes
// when the content changes, so the browser never needs to ask again.
const immutableCache = "public, max-age=31536000, immutable"

// assetVersion is the fingerprint of one static file (Mounts or Public), with what is
// needed to notice a change in dev without reading the file again.
type assetVersion struct {
	v    string
	mod  time.Time
	size int64
}

// Asset returns the URL of a file in Config.Mounts or Config.Public carrying a version derived
// from its content:
//
//	h.Link(h.Rel("stylesheet"), h.Href(c.Asset("/site.css")))
//	// → /site.css?v=8f3a1c92
//
// The point is the address changing when the content changes: a CDN or browser
// holding the old file is asked for a URL it has never seen, so a deploy cannot
// leave someone with new HTML and old CSS. It also makes a long
// StaticCacheControl safe.
//
// BasePath is applied, so Asset replaces Base()+path. An unknown file returns
// the path unchanged (with a warning in the log) rather than breaking the page.
//
// With Config.AssetBases, a file under one of its prefixes gets the address of
// that origin in production.
func (a *App) Asset(p string) string {
	if u := a.externalAsset(p); u != "" {
		return u
	}
	return a.cfg.BasePath + a.assetPath(p)
}

// Asset is App.Asset for a request; see it for details.
func (c *Ctx) Asset(p string) string { return c.app.Asset(p) }

func (a *App) assetPath(p string) string {
	if a.cfg.Public == nil && len(a.mounts) == 0 {
		return p // no static files at all: nothing to version, nothing to warn
	}
	name := strings.TrimPrefix(path.Clean("/"+p), "/")
	if name == "" || !fs.ValidPath(name) {
		return p
	}
	v := a.assetVersion(name)
	if v == "" {
		a.warnAsset(p)
		return p
	}
	a.warnShadowedAsset("/" + name)
	return p + "?v=" + v
}

// warnShadowedAsset complains when the file exists but the address belongs to
// a route spelled out in full, which answers before the static files: the URL
// Asset hands out would never reach the file. A route with a wildcard is not
// one of these — the file answers first (spec 148).
func (a *App) warnShadowedAsset(urlPath string) {
	r, ok := a.routes[urlPath]
	if !ok || hasWildcard(parsePattern(r.Pattern)) {
		return
	}
	a.warnOnce("asset-shadowed:"+urlPath,
		"trilha: Asset points at a path a route answers; the route wins and the file is never served",
		"path", urlPath, "route", r.Pattern)
}

// assetVersion returns the fingerprint of name, "" when there is no such file.
// In prod each file is read once; in dev a Stat decides whether to read again,
// so editing a stylesheet does not need a restart.
func (a *App) assetVersion(name string) string {
	a.assetMu.RLock()
	e, cached := a.assets[name]
	a.assetMu.RUnlock()
	if cached && a.cfg.Env != Dev {
		return e.v
	}
	external, listed := a.manifest["/"+name]
	fsys, file, ok := a.staticFile("/" + name)
	if !ok {
		return external.V // "" when it is not listed either
	}
	st, err := fs.Stat(fsys, file)
	if err != nil || st.IsDir() {
		return ""
	}
	if listed && external.Size == st.Size() && a.workerPolicy(name) == (WorkerPolicy{}) {
		return external.V // a mount full of big files is not read to be named
	}
	if cached && e.size == st.Size() && e.mod.Equal(st.ModTime()) {
		return e.v
	}
	f, err := fsys.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := assets.Hash()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	// The headers of a declared worker travel with the cached file, so changing
	// its policy has to change its address too, or a browser keeps the old one.
	if p := a.workerPolicy(name); p != (WorkerPolicy{}) {
		fmt.Fprintf(h, "%v", p)
	}
	e = assetVersion{v: assets.Version(h), mod: st.ModTime(), size: st.Size()}
	a.assetMu.Lock()
	if a.assets == nil {
		a.assets = map[string]assetVersion{}
	}
	a.assets[name] = e
	a.assetMu.Unlock()
	return e.v
}

// versionMatches reports whether v is the current fingerprint of name.
func (a *App) versionMatches(name, v string) bool {
	return v != "" && v == a.assetVersion(name)
}

// warnOnce logs a warning the first time a key appears; a warning that
// repeats per request is a warning nobody reads.
func (a *App) warnOnce(key, msg string, args ...any) { a.logOnce(a.log.Warn, key, msg, args...) }

// infoOnce is warnOnce for a deliberate choice: it is recorded, not
// complained about, and the boot log is where someone goes to find it.
func (a *App) infoOnce(key, msg string, args ...any) { a.logOnce(a.log.Info, key, msg, args...) }

func (a *App) logOnce(write func(string, ...any), key, msg string, args ...any) {
	a.warnedMu.Lock()
	if a.warned == nil {
		a.warned = map[string]bool{}
	}
	seen := a.warned[key]
	a.warned[key] = true
	a.warnedMu.Unlock()
	if !seen {
		write(msg, args...)
	}
}

// warnAsset complains once per path: a typo in a layout would otherwise write
// a line per rendered page.
func (a *App) warnAsset(p string) {
	a.assetMu.Lock()
	if a.assetWarned == nil {
		a.assetWarned = map[string]bool{}
	}
	seen := a.assetWarned[p]
	a.assetWarned[p] = true
	a.assetMu.Unlock()
	if !seen {
		a.log.Warn("trilha: Asset found no such file in Mounts or Public", "path", p)
	}
}
