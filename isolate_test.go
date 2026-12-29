package trilha

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/emersonjoe/trilha/h"
)

func isolateApp(cfg Config, page func(c *Ctx)) *App {
	if cfg.Logger == nil {
		cfg.Logger = quiet()
	}
	cfg.Public = fstest.MapFS{
		"sim.js":        {Data: []byte("postMessage(1)")},
		"assets/a.w.js": {Data: []byte("postMessage(2)")},
		"app.js":        {Data: []byte("1")},
		"m.wasm":        {Data: append([]byte("\x00asm\x01\x00\x00\x00"), bytes.Repeat([]byte{0}, 4096)...)},
	}
	a := New(cfg)
	a.Register(Route{Pattern: "/jogo", Page: func(c *Ctx) (h.Node, error) { page(c); return h.Text("jogo"), nil }})
	a.Register(Route{Pattern: "/vizinha", Page: func(c *Ctx) (h.Node, error) { return h.Text("x"), nil }})
	return a
}

// diretiva devolve as fontes de uma diretiva da política da resposta.
func diretiva(t *testing.T, a *App, path, nome string) string {
	t.Helper()
	for _, p := range strings.Split(get(t, a, "GET", path, "", nil).Header().Get("Content-Security-Policy"), "; ") {
		if d, v, _ := strings.Cut(p, " "); d == nome {
			return v
		}
	}
	return ""
}

// #341 — cada relaxação vale para a resposta que pediu e para mais nenhuma.
func TestRelaxacaoDaCSPValeSoNaRota(t *testing.T) {
	a := isolateApp(Config{Env: Prod}, func(c *Ctx) { c.AllowWasm(); c.AllowWasm(); c.AllowBlobWorkers(); c.AllowBlobImages() })
	if got := diretiva(t, a, "/jogo", "script-src"); !strings.HasPrefix(got, "'self' 'nonce-") || strings.Count(got, "'wasm-unsafe-eval'") != 1 || strings.Contains(got, "'unsafe-eval'") {
		t.Errorf("script-src: %q", got)
	}
	for d, want := range map[string]string{"img-src": "'self' data: blob:", "connect-src": "'self' blob:"} {
		if got := diretiva(t, a, "/jogo", d); got != want {
			t.Errorf("%s: %q, queria %q", d, got, want)
		}
	}
	// worker-src não existe na política padrão: nasce do script-src, que é onde
	// o navegador procuraria, e continua deixando o worker de arquivo passar.
	if got := diretiva(t, a, "/jogo", "worker-src"); !strings.HasPrefix(got, "'self'") || !strings.HasSuffix(got, "blob:") {
		t.Errorf("worker-src: %q", got)
	}
	viz := get(t, a, "GET", "/vizinha", "", nil).Header()
	for _, nao := range []string{"wasm", "blob:", "worker-src"} {
		if strings.Contains(viz.Get("Content-Security-Policy"), nao) {
			t.Errorf("a vizinha ganhou %s: %s", nao, viz.Get("Content-Security-Policy"))
		}
	}
	if viz.Get("Cross-Origin-Embedder-Policy") != "" || viz.Get("Trilha-Reload") != "" {
		t.Errorf("a vizinha mudou: %v", viz)
	}
}

// Uma política escrita à mão também é relaxada, porque a chamada na rota é uma
// decisão de quem escreve o app; e nada do que ela já permitia some.
func TestRelaxacaoSobreACSPDoApp(t *testing.T) {
	for _, c := range []struct{ csp, want string }{
		{"default-src 'none'", "default-src 'none'; script-src 'wasm-unsafe-eval'"},
		{"default-src 'self' https://a.example;", "default-src 'self' https://a.example; script-src 'self' https://a.example 'wasm-unsafe-eval'"},
		{"script-src 'none'; img-src x", "script-src 'wasm-unsafe-eval'; img-src x"},
		{"Script-Src 'self'", "script-src 'self' 'wasm-unsafe-eval'"},
		{"img-src 'self'", "img-src 'self'"}, // script não é restrito: nada a acrescentar
		{"script-src a, default-src b", "script-src a 'wasm-unsafe-eval', default-src b; script-src b 'wasm-unsafe-eval'"},
	} {
		a := isolateApp(Config{Env: Prod, Security: Security{CSP: c.csp}}, func(c *Ctx) { c.AllowWasm() })
		if got := get(t, a, "GET", "/jogo", "", nil).Header().Get("Content-Security-Policy"); got != c.want {
			t.Errorf("%q\n virou %q\nqueria %q", c.csp, got, c.want)
		}
	}
	for nome, s := range map[string]Security{"off": {CSP: Off}, "delegada": {Delegated: true}} {
		a := isolateApp(Config{Env: Prod, Security: s}, func(c *Ctx) { c.AllowWasm(); c.CrossOriginIsolate() })
		hd := get(t, a, "GET", "/jogo", "", nil).Header()
		if hd.Get("Content-Security-Policy") != "" || (s.Delegated && hd.Get("Cross-Origin-Embedder-Policy") != "") {
			t.Errorf("%s: %v", nome, hd)
		}
	}
}

func TestPaginaIsoladaEWorkerDeclarado(t *testing.T) {
	cfg := Config{Env: Prod, Security: Security{COOP: Off}, Workers: map[string]WorkerPolicy{
		"/sim.js": {Isolated: true}, "/assets/*.w.js": {Isolated: true, Wasm: true}, "/s*.js": {Wasm: true},
	}}
	a := isolateApp(cfg, func(c *Ctx) { c.CrossOriginIsolate() })
	hd := get(t, a, "GET", "/jogo", "", nil).Header()
	if hd.Get("Cross-Origin-Opener-Policy") != "same-origin" || hd.Get("Cross-Origin-Embedder-Policy") != "require-corp" || hd.Get("Trilha-Reload") != "1" {
		t.Errorf("página isolada: %v", hd)
	}
	for path, quer := range map[string]bool{"/sim.js": true, "/assets/a.w.js": true, "/app.js": false} {
		hd := get(t, a, "GET", path, "", nil).Header()
		if got := hd.Get("Cross-Origin-Embedder-Policy") == "require-corp"; got != quer {
			t.Errorf("%s: COEP = %v", path, got)
		}
		if got := strings.Contains(hd.Get("Content-Security-Policy"), "'wasm-unsafe-eval'"); got != quer {
			t.Errorf("%s: wasm = %v", path, got)
		}
	}
	// A política do worker vai junto com o arquivo guardado por um ano, então
	// mudar uma muda o endereço.
	if b := isolateApp(Config{Env: Prod}, func(*Ctx) {}); a.Asset("/sim.js") == b.Asset("/sim.js") || a.Asset("/app.js") != b.Asset("/app.js") {
		t.Errorf("versões: %s %s", a.Asset("/sim.js"), b.Asset("/sim.js"))
	}

	dev := isolateApp(Config{Env: Dev}, func(c *Ctx) { c.CrossOriginIsolate() })
	hd = get(t, dev, "GET", "/jogo", "", nil).Header()
	if hd.Get("Cross-Origin-Embedder-Policy") != `require-corp; report-to="trilha"` || hd.Get("Reporting-Endpoints") == "" {
		t.Errorf("em dev a recusa tem de chegar ao terminal: %v", hd)
	}
}

func TestCOEPECORPDoSiteInteiro(t *testing.T) {
	a := isolateApp(Config{Env: Prod, Security: Security{COEP: "credentialless", CORP: "same-origin"}}, func(*Ctx) {})
	for _, p := range []string{"/vizinha", "/app.js"} {
		hd := get(t, a, "GET", p, "", nil).Header()
		if hd.Get("Cross-Origin-Embedder-Policy") != "credentialless" || hd.Get("Cross-Origin-Resource-Policy") != "same-origin" {
			t.Errorf("%s: %v", p, hd)
		}
	}
	if hd := get(t, isolateApp(Config{Env: Prod}, func(*Ctx) {}), "GET", "/app.js", "", nil).Header(); hd.Get("Cross-Origin-Resource-Policy") != "" {
		t.Errorf("o padrão não manda CORP: %v", hd)
	}
}

// Depois que a resposta começou, o cabeçalho já saiu; o log diz qual chamada.
func TestRelaxarTardeAvisa(t *testing.T) {
	var log bytes.Buffer
	a := isolateApp(Config{Env: Prod, Logger: slog.New(slog.NewTextHandler(&log, nil))}, func(c *Ctx) {
		_ = c.Text(200, "x")
		c.AllowWasm()
	})
	get(t, a, "GET", "/jogo", "", nil)
	if !strings.Contains(log.String(), "AllowWasm after the response started") {
		t.Errorf("sem aviso: %s", log.String())
	}
}

// instantiateStreaming exige o tipo exato, e a tabela da máquina não decide.
func TestWasmSaiComOTipoCertoEComprimido(t *testing.T) {
	a := isolateApp(Config{Env: Prod}, func(*Ctx) {})
	for nome, hdr := range map[string]map[string]string{"puro": nil, "gzip": {"Accept-Encoding": "gzip"}} {
		rec := get(t, a, "GET", a.Asset("/m.wasm"), "", hdr)
		if ct := rec.Header().Get("Content-Type"); ct != "application/wasm" {
			t.Errorf("%s: %q", nome, ct)
		}
		if (rec.Header().Get("Content-Encoding") == "gzip") != (nome == "gzip") {
			t.Errorf("%s: Content-Encoding %q", nome, rec.Header().Get("Content-Encoding"))
		}
	}
}
