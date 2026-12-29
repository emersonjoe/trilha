package trilha

import (
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"encoding/json"
	"html"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/textproto"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/emersonjoe/trilha/h"
)

func gzipped(t *testing.T, s string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	_, _ = w.Write([]byte(s))
	_ = w.Close()
	return b.Bytes()
}

// An island asks for a file by path and gets the address of its content, for a
// whole folder, a mount included; a file that changes changes its address
// (#343).
func TestIslandAssets(t *testing.T) {
	build := func(texture string) (map[string]string, *App) {
		a := New(Config{Env: Prod, Secret: []byte(strings.Repeat("s", 40)), Logger: quiet(), BasePath: "/app",
			Public: fstest.MapFS{
				"game.js":              {Data: []byte("export default()=>{}")},
				"models/hero.gltf":     {Data: []byte(`{"buffers":[{"uri":"hero.bin"}]}`)},
				"models/hero.bin":      {Data: []byte("0123")},
				"models/.DS_Store":     {Data: []byte("x")},
				"models/skins/red.png": {Data: []byte(texture)},
				"private.txt":          {Data: []byte("not asked for")},
				// Nobody asks for these by name: they stand for hero.bin, or
				// are for the editor.
				"models/hero.bin.gz": {Data: []byte("z")}, "models/hero.bin.br": {Data: []byte("z")}, "models/hero.d.ts": {Data: []byte("t")},
				"models/all.tar.gz": {Data: []byte("a download, and no copy")},
			},
			Mounts: map[string]fs.FS{"/audio": fstest.MapFS{"hit.ogg": {Data: []byte("ogg")}, "ui/click.ogg": {Data: []byte("ogg2")}}},
		})
		a.Register(Route{Pattern: "/", Page: func(c *Ctx) (h.Node, error) {
			return c.Island("/game.js", nil, c.IslandAssets("/models/**", "/audio/*"), h.P(h.Text("fallback"))), nil
		}})
		body := get(t, a, "GET", "/", "", nil).Body.String()
		m := regexp.MustCompile(`data-trilha-assets="([^"]*)"`).FindStringSubmatch(body)
		if m == nil {
			t.Fatalf("no list in the page: %s", body)
		}
		var set map[string]string
		if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &set); err != nil {
			t.Fatal(err)
		}
		return set, a
	}
	set, a := build("red")
	for _, p := range []string{"/models/hero.gltf", "/models/hero.bin", "/models/all.tar.gz", "/models/skins/red.png", "/audio/hit.ogg"} {
		if !strings.HasPrefix(set[p], "/app"+p+"?v=") {
			t.Errorf("%s → %q", p, set[p])
			continue
		}
		if cc := get(t, a, "GET", strings.TrimPrefix(set[p], "/app"), "", nil).Header().Get("Cache-Control"); cc != immutableCache {
			t.Errorf("%s: Cache-Control %q", set[p], cc)
		}
	}
	if len(set) != 5 {
		t.Errorf("the page tells more than it was asked to: %v", set)
	}
	if again, _ := build("RED"); again["/models/skins/red.png"] == set["/models/skins/red.png"] ||
		again["/models/hero.bin"] != set["/models/hero.bin"] {
		t.Errorf("only the texture changed: %v → %v", set, again)
	}
}

// The type of a file and whether it goes out compressed do not depend on the
// machine, and a packed format is not compressed again (#344).
func TestStaticTypesAndCompression(t *testing.T) {
	text := strings.Repeat("0123456789 ", 400)
	a := New(Config{Env: Prod, Secret: []byte(strings.Repeat("s", 40)), Logger: quiet(),
		StaticTypes: map[string]string{".vrm": "model/gltf-binary", ".hdr": "image/x-mine"},
		Public: fstest.MapFS{
			"m.glb": {Data: []byte(text)}, "m.gltf": {Data: []byte(text)}, "m.bin": {Data: []byte(text)}, "m.ktx2": {Data: []byte(text)},
			"m.drc": {Data: []byte(text)}, "s.ogg": {Data: []byte(text)}, "a.vrm": {Data: []byte(text)}, "s.hdr": {Data: []byte(text)},
			"big.glb": {Data: []byte(text)}, "big.glb.gz": {Data: gzipped(t, text)}, "big.glb.br": {Data: []byte("pretend brotli")},
			"old.glb": {Data: []byte(text)}, "old.glb.gz": {Data: gzipped(t, "yesterday")},
		}})
	for file, want := range map[string]struct {
		ct, enc string
	}{
		"/m.glb": {"model/gltf-binary", "gzip"}, "/m.gltf": {"model/gltf+json", "gzip"}, "/m.bin": {"application/octet-stream", "gzip"},
		"/m.ktx2": {"image/ktx2", ""}, "/m.drc": {"application/octet-stream", ""}, "/s.ogg": {"audio/ogg", ""},
		"/a.vrm": {"model/gltf-binary", ""}, "/s.hdr": {"image/x-mine", ""},
		"/big.glb": {"model/gltf-binary", "gzip"}, "/old.glb": {"model/gltf-binary", "gzip"},
	} {
		rec := get(t, a, "GET", file, "", map[string]string{"Accept-Encoding": "gzip"})
		if rec.Header().Get("Content-Type") != want.ct || rec.Header().Get("Content-Encoding") != want.enc {
			t.Errorf("%s: %q %q, want %v", file, rec.Header().Get("Content-Type"), rec.Header().Get("Content-Encoding"), want)
		}
		if want.enc == "" {
			continue
		}
		if cl := rec.Header().Get("Content-Length"); cl != strconv.Itoa(rec.Body.Len()) {
			t.Errorf("%s: Content-Length %q for %d bytes", file, cl, rec.Body.Len())
		}
		zr, err := gzip.NewReader(rec.Body)
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := io.ReadAll(zr); string(got) != text {
			t.Errorf("%s: decompressed to %.20q", file, got)
		}
	}
	rec := get(t, a, "GET", "/big.glb", "", map[string]string{"Accept-Encoding": "gzip, br"})
	if rec.Header().Get("Content-Encoding") != "br" || rec.Body.String() != "pretend brotli" ||
		!strings.Contains(rec.Header().Get("Vary"), "Accept-Encoding") || !strings.HasPrefix(rec.Header().Get("ETag"), "W/") {
		t.Errorf("brotli beside the file: %v %q", rec.Header(), rec.Body)
	}
	if again := get(t, a, "GET", "/big.glb", "", map[string]string{"Accept-Encoding": "br", "If-None-Match": rec.Header().Get("ETag")}); again.Code != 304 {
		t.Errorf("revalidation: %d", again.Code)
	}
	rec = get(t, a, "GET", "/big.glb", "", map[string]string{"Accept-Encoding": "gzip, br", "Range": "bytes=0-9"})
	if rec.Code != 206 || rec.Body.String() != text[:10] || rec.Header().Get("Content-Encoding") != "" {
		t.Errorf("Range: %d %q %v", rec.Code, rec.Body, rec.Header())
	}
}

// What the page needs first is in the HTML, versioned: the island's module and
// its static imports, not what waits behind an import() nor a lazy island
// (#345).
func TestPreloads(t *testing.T) {
	a := New(Config{Env: Prod, Secret: []byte(strings.Repeat("s", 40)), Logger: quiet(), Public: fstest.MapFS{
		"game.js":  {Data: []byte(`import{a}from"./core.js";const f=()=>import("./late.js")`)},
		"core.js":  {Data: []byte(`export const a=1`)},
		"late.js":  {Data: []byte(`export{}`)},
		"below.js": {Data: []byte(`export{}`)},
		"hero.glb": {Data: []byte("glb")}, "sky.avif": {Data: []byte("avif")},
	}})
	a.Register(Route{Pattern: "/", Page: func(c *Ctx) (h.Node, error) {
		c.Preload("/hero.glb", "fetch")
		c.Preload("/hero.glb", "fetch")
		c.Preload("/sky.avif", "image", PriorityHigh)
		c.Preload("/hit.ogg", "audio") // no browser does it
		return h.Html(h.Head(h.Title(h.Text("t"))), h.Body(c.Island("/game.js", nil), c.Island("/below.js", nil, IslandLazy))), nil
	}})
	rec := get(t, a, "GET", "/", "", nil)
	body := rec.Body.String()
	for _, want := range []string{
		`<link rel="modulepreload" href="` + a.Asset("/game.js") + `" nonce="`, `<link rel="modulepreload" href="` + a.Asset("/core.js") + `"`,
		`<link rel="preload" href="` + a.Asset("/hero.glb") + `" as="fetch" crossorigin>`,
		`<link rel="preload" href="` + a.Asset("/sky.avif") + `" as="image" fetchpriority="high">`, `data-trilha-lazy`,
	} {
		if strings.Count(body, want) != 1 {
			t.Errorf("%d times %s in\n%s", strings.Count(body, want), want, body)
		}
	}
	for _, no := range []string{`modulepreload" href="/late.js`, `modulepreload" href="/below.js`, "audio"} {
		if strings.Contains(body, no) {
			t.Errorf("%s in\n%s", no, body)
		}
	}
	if m, p := strings.Index(body, "importmap"), strings.Index(body, "modulepreload"); m < 0 || m > p {
		t.Error("a module preloaded before the import map turns the map off")
	}
	if l := strings.Join(rec.Header().Values("Link"), ", "); l != "<"+a.Asset("/hero.glb")+">; rel=preload; as=fetch; crossorigin, <"+
		a.Asset("/sky.avif")+">; rel=preload; as=image; fetchpriority=high" {
		t.Errorf("Link: %s", l)
	}
}

func TestEarlyHints(t *testing.T) {
	a := New(Config{Env: Prod, Secret: []byte(strings.Repeat("s", 40)), Logger: quiet(), Public: fstest.MapFS{"hero.glb": {Data: []byte("glb")}}})
	slow := make(chan struct{})
	a.Register(Route{Pattern: "/", Page: func(c *Ctx) (h.Node, error) {
		c.CSRFToken() // sets a cookie, which belongs to the final answer
		c.Preload("/hero.glb", "fetch")
		c.EarlyHints()
		<-slow
		return h.P(h.Text("ok")), nil
	}})
	srv := httptest.NewUnstartedServer(a.Handler())
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()
	var hints []http.Header
	req, _ := http.NewRequest("GET", srv.URL, nil)
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{
		Got1xxResponse: func(code int, hdr textproto.MIMEHeader) error {
			hints = append(hints, http.Header(hdr))
			close(slow) // the page only goes on once the hint has arrived
			return nil
		}}))
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if len(hints) != 1 || !strings.HasPrefix(hints[0].Get("Link"), "<"+a.Asset("/hero.glb")+">") || hints[0].Get("Content-Security-Policy") == "" ||
		hints[0].Get("Set-Cookie") != "" || hints[0].Get("X-Frame-Options") != "" {
		t.Errorf("103: %v", hints)
	}
	if res.StatusCode != 200 || res.Header.Get("Set-Cookie") == "" || len(res.Header.Values("Link")) != 1 || res.Header.Get("X-Frame-Options") == "" {
		t.Errorf("final: %d %v", res.StatusCode, res.Header)
	}

	// HTTP/1.1: nothing before the answer.
	plain := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: srv.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs}, TLSNextProto: map[string]func(string, *tls.Conn) http.RoundTripper{}}}
	hints = nil
	if res, err = plain.Do(req); err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if len(hints) != 0 || res.ProtoMajor != 1 {
		t.Errorf("a 103 over HTTP/1: %v", hints)
	}
}
