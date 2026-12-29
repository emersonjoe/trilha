package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emersonjoe/trilha/internal/assets"
)

// push sends what changed, the manifest last, and --check says what the
// destination lacks (#346). Against a bucket and against a folder.
func TestAssetsPush(t *testing.T) {
	t.Setenv("TRILHA_LANG", "en")
	t.Setenv("AWS_ACCESS_KEY_ID", "k")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "s")
	var mu sync.Mutex
	objects, headers, order := map[string]string{}, map[string]http.Header{}, []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=k/") {
			w.WriteHeader(403)
			return
		}
		key := strings.TrimPrefix(r.URL.Path, "/")
		switch r.Method {
		case "PUT":
			b, _ := io.ReadAll(r.Body)
			objects[key], headers[key] = string(b), r.Header.Clone()
			order = append(order, key)
		default:
			b, ok := objects[key]
			if !ok {
				w.WriteHeader(404)
				return
			}
			http.ServeContent(w, r, "", time.Time{}, strings.NewReader(b))
		}
	}))
	defer srv.Close()
	disk := t.TempDir()
	for name, dest := range map[string]string{"s3": "s3://bucket/game?endpoint=" + srv.URL, "folder": disk} {
		t.Run(name, func(t *testing.T) {
			p := islandsProject(t, map[string]string{
				"public/models/.external": "", "public/models/hero.gltf": "{}", "public/models/skins/red one.png": "red",
				"public/site.css": "a",
			})
			to, err := openTarget(dest)
			if err != nil {
				t.Fatal(err)
			}
			push := func(check bool) (string, error) {
				var out strings.Builder
				err := pushAssets(context.Background(), p.Root, to, check, &out)
				return out.String(), err
			}
			if out, err := push(true); err == nil || !strings.Contains(out, "/models/hero.gltf is not there") {
				t.Fatalf("check before push: %v %s", err, out)
			}
			for i, want := range []string{"2 sent, 0 already", "0 sent, 2 already"} {
				if out, err := push(false); err != nil || !strings.Contains(out, want) {
					t.Fatalf("push %d: %v %s", i, err, out)
				}
			}
			if out, err := push(true); err != nil {
				t.Fatalf("check after push: %v %s", err, out)
			}
			if err := os.WriteFile(filepath.Join(p.Root, "public/models/skins/red one.png"), []byte("RED"), 0o644); err != nil {
				t.Fatal(err)
			}
			if out, err := push(true); err == nil || !strings.Contains(out, "red one.png is there in another version") || strings.Contains(out, "hero") {
				t.Fatalf("check after a change: %v %s", err, out)
			}
			if out, err := push(false); err != nil || !strings.Contains(out, "1 sent, 1 already") {
				t.Fatalf("push of the change: %v %s", err, out)
			}
		})
	}
	const png, man = "bucket/game/models/skins/red one.png", "bucket/game/" + assets.ManifestFile
	if objects[png] != "RED" || headers[png].Get("Content-Type") != "image/png" || !strings.Contains(headers[png].Get("Cache-Control"), "immutable") {
		t.Errorf("object: %q %v", objects[png], headers[png])
	}
	if headers[man].Get("Cache-Control") != "no-cache" || order[len(order)-1] != man || len(order) != 5 {
		t.Errorf("manifest: %v, order %v", headers[man], order)
	}
	if got := read(t, filepath.Join(disk, "models/skins/red one.png")); got != "RED" {
		t.Errorf("folder: %q", got)
	}
}

func TestManifestSurvivesAMachineWithoutTheFiles(t *testing.T) {
	p := islandsProject(t, map[string]string{"public/models/.external": "", "public/models/hero.glb": "hero", "public/site.css": "a"})
	first, err := writeManifest(p.Root)
	if err != nil || len(first) != 1 {
		t.Fatal(first, err)
	}
	if err := os.Remove(filepath.Join(p.Root, "public/models/hero.glb")); err != nil {
		t.Fatal(err)
	}
	if again, err := writeManifest(p.Root); err != nil || again["/models/hero.glb"] != first["/models/hero.glb"] {
		t.Errorf("a checkout without the heavy files forgot them: %v %v", again, err)
	}
	if err := os.Remove(filepath.Join(p.Root, "public/models/.external")); err != nil {
		t.Fatal(err)
	}
	if m, err := writeManifest(p.Root); err != nil || m != nil {
		t.Errorf("no folder is marked: %v %v", m, err)
	}
	if _, err := os.Stat(filepath.Join(p.Root, "public", assets.ManifestFile)); !os.IsNotExist(err) {
		t.Errorf("the manifest stayed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(p.Root, "public/.external"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := writeManifest(p.Root); err == nil {
		t.Error("the whole public/ was left out")
	}
}

func TestOverlayAndBudgetLeaveExternalOut(t *testing.T) {
	big := strings.Repeat("0123456789abcdef", 5<<16) // 5 MB
	p := islandsProject(t, map[string]string{
		"public/models/.external": "", "public/models/hero.glb": big, "public/islands.d.ts": "x",
		"public/map.glb": big, "public/packed.glb": big, "public/packed.glb.gz": "z", "public/site.css": "a",
	})
	files, total, plain, err := embeddedFiles(p.Root)
	if err != nil || files[0].name != "/map.glb" && files[0].name != "/packed.glb" || total>>20 != 10 || strings.Join(plain, " ") != "/map.glb" {
		t.Errorf("%v %d %v %v", files, total, plain, err)
	}
	name, err := binaryOverlay(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(name)
	var o struct{ Replace map[string]string }
	if err := json.Unmarshal([]byte(read(t, name)), &o); err != nil {
		t.Fatal(err)
	}
	for f, gone := range map[string]bool{"models/hero.glb": true, "islands.d.ts": true, "map.glb": false, "site.css": false} {
		if _, ok := o.Replace[filepath.Join(p.Root, "public", filepath.FromSlash(f))]; ok != gone {
			t.Errorf("%s: out of the binary %v, want %v", f, ok, gone)
		}
	}
}
