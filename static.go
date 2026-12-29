package trilha

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"sort"
	"strings"

	"github.com/emersonjoe/trilha/internal/assets"
)

// mount is one entry of Config.Mounts, with the prefix already normalized.
type mount struct {
	prefix string // "/icons/", always with both slashes
	fsys   fs.FS
}

// parseMounts sorts the mounts from the longest prefix to the shortest, so
// "/icons/" is tried before "/".
func (a *App) parseMounts() {
	a.mounts = a.mounts[:0]
	for prefix, fsys := range a.cfg.Mounts {
		if fsys == nil {
			continue
		}
		p := "/" + strings.Trim(prefix, "/")
		if p != "/" {
			p += "/"
		}
		a.mounts = append(a.mounts, mount{prefix: p, fsys: fsys})
	}
	sort.Slice(a.mounts, func(i, j int) bool { return len(a.mounts[i].prefix) > len(a.mounts[j].prefix) })
}

// staticFile resolves a URL path to the file system that has the file: the
// mounts first, longest prefix first, then Public. A mount that matches the
// prefix but not the file falls through, so "/" is a usable catch-all.
func (a *App) staticFile(urlPath string) (fsys fs.FS, name string, ok bool) {
	p := path.Clean("/" + urlPath)
	for _, m := range a.mounts {
		if !strings.HasPrefix(p, m.prefix) {
			continue
		}
		if n := strings.TrimPrefix(p, m.prefix); n != "" && fs.ValidPath(n) {
			if st, err := fs.Stat(m.fsys, n); err == nil && !st.IsDir() {
				return m.fsys, n, true
			}
		}
	}
	if a.cfg.Public == nil {
		return nil, "", false
	}
	n := strings.TrimPrefix(p, "/")
	if n == "" || !fs.ValidPath(n) {
		return nil, "", false
	}
	if st, err := fs.Stat(a.cfg.Public, n); err != nil || st.IsDir() {
		return nil, "", false
	}
	return a.cfg.Public, n, true
}

// serveStatic serves a file from cfg.Mounts or cfg.Public when it exists.
// Directories and invalid paths are not served. Returns false when nothing
// was written.
func (a *App) serveStatic(w http.ResponseWriter, req *http.Request) bool {
	fsys, file, ok := a.staticFile(req.URL.Path)
	if !ok {
		return false
	}
	// The name given out is the one from the URL, not the one inside the
	// mount: it is what tells two mounts apart in StaticHeaders.
	name := strings.TrimPrefix(path.Clean("/"+req.URL.Path), "/")
	if a.cfg.Env != Dev && (strings.HasSuffix(name, ".d.ts") || name == assets.ManifestFile) {
		// Declarations are for the editor. islands.d.ts sits in public/ to be
		// beside the modules it describes, and told whoever asked the props of
		// every island, those behind a login included (#348).
		return false
	}
	switch {
	case a.cfg.Env == Dev:
		w.Header().Set("Cache-Control", "no-cache")
	case req.URL.RawQuery != "" && a.versionMatches(name, req.URL.Query().Get("v")):
		// Só a versão certa ganha o cache de um ano: um "?v=" adivinhado
		// congelaria o arquivo errado no navegador de quem clicou.
		w.Header().Set("Cache-Control", immutableCache)
	case a.cfg.StaticCacheControl != "":
		w.Header().Set("Cache-Control", a.cfg.StaticCacheControl)
	default:
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	// A mesma impressão digital que vai no "?v=" serve de ETag: dois deploys
	// do mesmo conteúdo respondem a mesma etiqueta, e http.ServeFileFS cuida
	// da comparação e do 304 a partir daqui.
	v := a.assetVersion(name)
	if v != "" {
		w.Header().Set("ETag", `"`+v+`"`)
	}
	ct := a.staticType(name)
	if ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	a.hintUnversioned(req, name)
	a.applyWorkerPolicy(w.Header(), name)
	if a.cfg.StaticHeaders != nil {
		a.cfg.StaticHeaders(name, w.Header())
	}
	// A compressed file made beside this one comes first; then versioned text,
	// compressed once and answered from memory (#305); everything else goes
	// through ServeFileFS and, if it is text, the response writer compresses it
	// on the way.
	if staticCompressible(name, ct) &&
		(a.servePrecompressed(w, req, fsys, file, name, v) || a.serveStaticGzip(w, req, fsys, file, name, v)) {
		return true
	}
	http.ServeFileFS(w, req, fsys, file)
	return true
}

// staticType is the media type of a static file. The table mime reads comes
// from the machine (/etc/mime.types, the Windows registry), so the same binary
// answered differently in a container and on a laptop, and with nosniff a wrong
// type is a refused file: instantiateStreaming takes only application/wasm, a
// module script only JavaScript. What is not here is left to mime.
func (a *App) staticType(name string) string {
	ext := strings.ToLower(path.Ext(name))
	if ct, ok := a.cfg.StaticTypes[ext]; ok {
		return ct
	}
	if ct, ok := assets.Types[ext]; ok {
		return ct
	}
	return mime.TypeByExtension(ext)
}

// staticCompressible adds to the text types the binary ones that hold plain
// numbers: geometry that no Draco or Meshopt packed. Only for static files,
// which are compressed once; a response of the app with these types is not
// worth the work on every request.
func staticCompressible(name, ct string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".glb", ".bin":
		return true
	case ".drc", ".basis", ".ktx2", ".ktx":
		return false
	}
	return compressible(ct)
}

// hintUnversioned tells whoever is developing that code in the page fetched a
// static file by its bare path: in production that answer is an hour old at
// worst, and the code that asked for it is not. Sec-Fetch-Dest "empty" is a
// fetch or an XMLHttpRequest; what the HTML itself loads says what it is.
func (a *App) hintUnversioned(req *http.Request, name string) {
	if a.cfg.Env != Dev || req.URL.Query().Has("v") || req.Header.Get("Sec-Fetch-Dest") != "empty" ||
		strings.HasSuffix(name, ".js") || strings.HasSuffix(name, ".json") && strings.HasPrefix(name, ".well-known/") {
		return
	}
	a.infoOnce("unversioned:"+name, "trilha: a script fetched a static file without its version; after a deploy it can get the old one for an hour",
		"file", "/"+name, "fix", "c.IslandAssets and island.asset, or c.Asset in the props")
}
