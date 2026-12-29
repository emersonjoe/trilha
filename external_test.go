package trilha

import (
	"encoding/json"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/emersonjoe/trilha/h"
	"github.com/emersonjoe/trilha/internal/assets"
)

func manifestOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	m := assets.Manifest{}
	for n, src := range files {
		v, err := assets.VersionOf(strings.NewReader(src))
		if err != nil {
			t.Fatal(err)
		}
		m[n] = assets.Entry{V: v, Size: int64(len(src))}
	}
	raw, _ := json.Marshal(m)
	return raw
}

// Heavy files live somewhere else and the page asks for them there, with the
// version from the manifest; the policy lets that origin in for data and not
// for scripts (#346).
func TestAssetBases(t *testing.T) {
	models := map[string]string{"/models/hero.glb": "hero", "/models/skins/red.png": "red"}
	public := fstest.MapFS{
		"game.js": {Data: []byte("export default()=>{}")}, "models/lib.js": {Data: []byte("1")}, "local.png": {Data: []byte("p")},
		assets.ManifestFile: {Data: manifestOf(t, models)},
	}
	cfg := Config{Env: Prod, Secret: []byte(strings.Repeat("s", 40)), Logger: quiet(), BasePath: "/app", Public: public,
		AssetBases: map[string]string{"/models": "https://cdn.example.com/game/"}}
	a := New(cfg)
	a.Register(Route{Pattern: "/", Page: func(c *Ctx) (h.Node, error) {
		c.Preload("/models/hero.glb", "fetch")
		return c.Island("/game.js", nil, c.IslandAssets("/models/**")), nil
	}})
	const hero = "https://cdn.example.com/game/models/hero.glb?v="
	if got := a.Asset("/models/hero.glb"); !strings.HasPrefix(got, hero) || len(got) != len(hero)+8 {
		t.Errorf("Asset: %s", got)
	}
	for _, p := range []string{"/local.png", "/models/lib.js"} { // not under the prefix; code
		if got := a.Asset(p); !strings.HasPrefix(got, "/app"+p+"?v=") {
			t.Errorf("%s left the app: %s", p, got)
		}
	}
	rec := get(t, a, "GET", "/", "", nil)
	if b := rec.Body.String(); strings.Count(b, hero) != 2 || !strings.Contains(b, "/models/skins/red.png") {
		t.Errorf("page: %s", b)
	}
	csp := rec.Header().Get("Content-Security-Policy")
	for _, d := range strings.Split(csp, ";") {
		name, _, _ := strings.Cut(strings.TrimSpace(d), " ")
		want := name == "img-src" || name == "media-src" || name == "font-src" || name == "connect-src"
		if strings.Contains(d, "https://cdn.example.com") != want {
			t.Errorf("CSP: %s", d)
		}
	}
	if rec := get(t, a, "GET", "/"+assets.ManifestFile, "", nil); rec.Code != 404 {
		t.Errorf("the manifest is served: %d", rec.Code)
	}

	// The same folder on a disk beside the binary: the address is the app's,
	// and a file that is not what the manifest says is read.
	cfg.AssetBases = nil
	cfg.Mounts = map[string]fs.FS{"/models": fstest.MapFS{"hero.glb": {Data: []byte("hero")}, "skins/red.png": {Data: []byte("other red")}}}
	b := New(cfg)
	if got := b.Asset("/models/hero.glb"); got != "/app/models/hero.glb?v="+strings.TrimPrefix(a.Asset("/models/hero.glb"), hero) {
		t.Errorf("mounted: %s", got)
	}
	if v := b.assetVersion("models/skins/red.png"); v == b.manifest["/models/skins/red.png"].V {
		t.Error("a mount with another file got the version of the manifest")
	}

	// In dev everything is local.
	cfg.Env, cfg.Mounts = Dev, nil
	cfg.AssetBases = map[string]string{"/models": "https://cdn.example.com"}
	cfg.Public = fstest.MapFS{"models/hero.glb": {Data: []byte("hero")}}
	if got := New(cfg).Asset("/models/hero.glb"); !strings.HasPrefix(got, "/app/models/hero.glb?v=") {
		t.Errorf("dev: %s", got)
	}
}

func TestAssetBasesRefusesWhatIsNotAnOrigin(t *testing.T) {
	for _, bad := range []string{"cdn.example.com", "/x", "https://u:p@cdn.example.com", "https://cdn.example.com?x=1", "javascript:alert(1)"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%q was accepted", bad)
				}
			}()
			New(Config{Env: Prod, Secret: []byte(strings.Repeat("s", 40)), Logger: quiet(), AssetBases: map[string]string{"/m": bad}})
		}()
	}
}
