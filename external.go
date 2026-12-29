package trilha

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/emersonjoe/trilha/internal/assets"
)

// public/ travels in the binary, which is right for a site and wrong for
// hundreds of megabytes of models and sound (#346). A folder with an empty
// .external file stays out of it; trilha build lists what is in it in
// assets.manifest.json, so the app names the files without having them, and
// Config.AssetBases or a mount says where they are.

type assetBase struct{ prefix, base, origin string }

// loadAssetBases reads Config.AssetBases and the manifest. In dev both are left
// alone: the files are on the disk of whoever is editing them.
func (a *App) loadAssetBases() {
	a.assetBases, a.manifest = nil, nil
	if a.cfg.Env == Dev {
		return
	}
	for prefix, base := range a.cfg.AssetBases {
		u, err := url.Parse(base)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
			panic("trilha: Config.AssetBases: " + strconv.Quote(base) + " must be scheme://host[/path]")
		}
		p := "/" + strings.Trim(prefix, "/")
		if p != "/" {
			p += "/"
		}
		a.assetBases = append(a.assetBases, assetBase{prefix: p, base: strings.TrimSuffix(base, "/"), origin: u.Scheme + "://" + u.Host})
	}
	sort.Slice(a.assetBases, func(i, j int) bool {
		x, y := a.assetBases[i], a.assetBases[j]
		if len(x.prefix) != len(y.prefix) {
			return len(x.prefix) > len(y.prefix)
		}
		return x.prefix < y.prefix
	})
	if a.cfg.Public == nil {
		return
	}
	raw, err := fs.ReadFile(a.cfg.Public, assets.ManifestFile)
	if err != nil {
		return
	}
	if err := json.Unmarshal(raw, &a.manifest); err != nil {
		a.log.Error("trilha: public/"+assets.ManifestFile+" cannot be read; run trilha build", "err", err)
		return
	}
	lost, example := 0, ""
	for name := range a.manifest {
		if a.baseOf(name) != nil {
			continue
		}
		if _, _, ok := a.staticFile(name); !ok {
			if lost++; example == "" || name < example {
				example = name
			}
		}
	}
	if lost > 0 {
		a.log.Error("trilha: files left out of the binary have nowhere to come from; give their folder a Config.AssetBases or a Config.Mounts",
			"files", lost, "example", example)
	}
}

// baseOf is the origin a file goes to, nil for the app itself. The code of the
// app always comes from the app: a script from elsewhere would need another
// policy, and a worker cannot come from elsewhere at all.
func (a *App) baseOf(urlPath string) *assetBase {
	switch strings.ToLower(path.Ext(urlPath)) {
	case ".js", ".mjs", ".css", ".wasm", ".html":
		return nil
	}
	for i := range a.assetBases {
		if strings.HasPrefix(urlPath, a.assetBases[i].prefix) {
			return &a.assetBases[i]
		}
	}
	return nil
}

func (a *App) externalAsset(p string) string {
	if len(a.assetBases) == 0 {
		return ""
	}
	name := path.Clean("/" + p)
	b := a.baseOf(name)
	if b == nil {
		return ""
	}
	v := a.assetVersion(strings.TrimPrefix(name, "/"))
	if v == "" {
		return "" // Asset says so in the log
	}
	return b.base + name + "?v=" + v
}

// allowAssetOrigins lets the page load from the origins of AssetBases what they
// hold, and no script.
func (a *App) allowAssetOrigins(h http.Header) {
	seen := map[string]bool{}
	for _, b := range a.assetBases {
		if seen[b.origin] {
			continue
		}
		seen[b.origin] = true
		for _, d := range []string{"img-src", "media-src", "font-src", "connect-src"} {
			addCSPSource(h, d, b.origin)
		}
	}
}
