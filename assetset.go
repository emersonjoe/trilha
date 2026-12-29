package trilha

import (
	"encoding/json"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/emersonjoe/trilha/h"
	"github.com/emersonjoe/trilha/internal/assets"
)

// An import map versions the modules an island imports and nothing else: a
// model, a texture or a sound is asked for by a path written in the code, and
// a path without a version is cached for an hour, so after a deploy the new
// island ran with the old model (#343). Assets hands the versioned addresses
// of whole folders over.

// Assets returns the versioned address of every static file (Mounts and
// Public) that matches one of the patterns, keyed by its path:
//
//	c.Assets("/models/*", "/audio/**")
//	// → {"/models/hero.glb": "/models/hero.glb?v=8f3a1c92", …}
//
// "*" matches inside one folder, "**" any depth below it. Whoever receives the
// map learns the names in it, so name the folders the page uses and not "/**".
// For an island, Ctx.IslandAssets does this and gives it island.asset.
func (c *Ctx) Assets(patterns ...string) map[string]string { return c.app.assetSet(patterns) }

// IslandAssets lets an island ask for static files by path: it goes among the
// children of Ctx.Island and island.asset(path) answers the versioned address.
//
//	c.Island("/game.js", props, c.IslandAssets("/models/**", "/audio/*"), fallback)
//
//	loader.load(island.asset("/models/hero.glb"))
//	manager.setURLModifier(island.assetURL) // what a .gltf refers to
//
// The patterns are those of Ctx.Assets.
func (c *Ctx) IslandAssets(patterns ...string) h.Node {
	js, _ := json.Marshal(c.app.assetSet(patterns)) // a map of strings always encodes
	return h.Data("trilha-assets", string(js))
}

type assetSetEntry struct {
	set map[string]string
	at  time.Time
}

// assetSet is kept for the life of the process in prod, where the files do not
// change; in dev the folders are read again, at most once a second.
func (a *App) assetSet(patterns []string) map[string]string {
	key := strings.Join(patterns, "\x00")
	if v, ok := a.assetSets.Load(key); ok {
		if e := v.(assetSetEntry); a.cfg.Env != Dev || time.Since(e.at) < time.Second {
			return copyMap(e.set)
		}
	}
	out := map[string]string{}
	files := a.staticNames()
	for _, p := range patterns {
		re := globRegexp(p)
		hit := false
		for _, name := range files {
			if !re.MatchString(name) {
				continue
			}
			if v := a.assetVersion(strings.TrimPrefix(name, "/")); v != "" {
				out[name], hit = a.Asset(name), true
			}
		}
		if !hit {
			a.warnOnce("assets:"+p, "trilha: Assets matched no file in Mounts or Public", "pattern", p)
		}
	}
	a.assetSets.Store(key, assetSetEntry{set: out, at: time.Now()})
	return copyMap(out)
}

func copyMap(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// staticNames lists the URL path of the static files somebody asks for by name.
func (a *App) staticNames() []string {
	seen := map[string]bool{}
	walk := func(prefix string, fsys fs.FS) {
		_ = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil //nolint:nilerr // an unreadable folder has no file to offer
			}
			if p != "." && strings.HasPrefix(d.Name(), ".") {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if !d.IsDir() {
				seen[prefix+p] = true
			}
			return nil
		})
	}
	for _, m := range a.mounts {
		walk(m.prefix, m.fsys)
	}
	if a.cfg.Public != nil {
		walk("/", a.cfg.Public)
	}
	for n := range a.manifest {
		seen[n] = true
	}
	out := make([]string, 0, len(seen))
	for n := range seen {
		if assets.ByName(n, func(o string) bool { return seen[o] }) {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// globRegexp reads "*" and "?" inside a folder and "**" across them.
func globRegexp(pattern string) *regexp.Regexp {
	q := regexp.QuoteMeta(path.Clean("/" + pattern))
	q = strings.ReplaceAll(q, `\*\*`, `.+`)
	q = strings.ReplaceAll(q, `\*`, `[^/]*`)
	q = strings.ReplaceAll(q, `\?`, `[^/]`)
	return regexp.MustCompile("^" + q + "$")
}
