package uitest_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/emersonjoe/trilha/uitest"
)

// screens is every page of the fixture a signed-in administrator can open:
// the recipes' screens and the patterns. One more screen is one more row.
var screens = []string{
	"/", "/admin", "/admin/usuarios", "/admin/auditoria", "/admin/aprovacoes", "/admin/busca",
	"/billing", "/billing/planos", "/billing/faturas", "/notificacoes", "/notificacoes/fila", "/conexoes",
	"/padroes/lista", "/padroes/formulario", "/padroes/envio", "/fluxos/ilha", "/fluxos/nav", "/fluxos/dica",
}

// formsWithoutToken lists, on the current page, the forms that post without
// the hidden CSRF field — in the DOM the browser built, scripts included.
const formsWithoutToken = `[...document.forms].filter((f) => f.method === "post" && !f.querySelector("[name=_csrf]"))` +
	`.map((f) => f.getAttribute("action") || f.id || "(form)")`

// Every screen, in the browser: the policy refused nothing — every inline
// script and style carries the nonce — and every form that posts carries its
// token. The control page proves the first check sees a refusal when there is
// one.
func TestUISecurityEveryScreen(t *testing.T) {
	run(t, func(s *uitest.Session) {
		s.Navigate("/fluxos/semnonce")
		s.WaitJS("the control page's script was refused", `document.title !== "ran"`)
		if v := s.CSPViolations(); len(v) == 0 || !strings.Contains(strings.Join(v, " "), "script-src") {
			s.Fail(uitest.Failure{Step: "control", Want: "a script-src violation on the page without nonce", Got: strings.Join(v, "; "),
				Fix: "the CSP watch of uitest is not recording; nothing below can be trusted"})
		}

		signIn(s, adminEmail, adminPassword)
		for _, path := range screens {
			s.Navigate(path)
			if v := s.CSPViolations(); len(v) > 0 {
				s.Fail(uitest.Failure{Step: "CSP " + path, Want: "no violation", Got: strings.Join(v, "; "),
					Fix: "E_CSP_NONCE: write inline scripts and styles with trilha.NonceAttr(c), or move them to public/"})
			}
			var bad []string
			s.Eval(formsWithoutToken, &bad)
			if len(bad) > 0 {
				s.Fail(uitest.Failure{Step: "CSRF " + path, Want: "every posting form with _csrf", Got: strings.Join(bad, ", "),
					Fix: "put trilha.CSRFInput(c) inside the form"})
			}
		}
	})
}

// A secret saved through the connections screen never comes back in the
// HTML — not in the list, not in the form that edits it.
func TestUISecretNeverInHTML(t *testing.T) {
	const secret = "sk_uitest_4f9a1c7e2b8d6035_never_shown"
	run(t, func(s *uitest.Session) {
		signIn(s, adminEmail, adminPassword)
		s.Navigate("/conexoes")
		s.Fill("#name", "provedor")
		s.Fill("#url", "https://api.example.com")
		s.Select("#auth", "bearer")
		s.Fill("#secret", secret)
		s.Click(".ui-connections-form button[type=submit]")
		s.WantText("body", "provedor")

		pages := []string{"/conexoes"}
		var edit string
		s.Eval(`[...document.querySelectorAll("a[href*='conexoes?']")].map((a) => a.getAttribute("href"))[0] || ""`, &edit)
		if edit != "" {
			pages = append(pages, edit)
		}
		for _, p := range pages {
			s.Navigate(p)
			var html string
			s.Eval(`document.documentElement.outerHTML`, &html)
			if strings.Contains(html, secret) {
				s.Fail(uitest.Failure{Step: "secret " + p, Want: "the secret absent from the HTML", Got: "it is in the page",
					Fix: "show that a secret is set (ui.SecretFieldWithPresence), never its value"})
			}
		}
	})
}

// compilesWasm asks the browser for the smallest module there is.
const compilesWasm = `WebAssembly.compile(new Uint8Array([0, 97, 115, 109, 1, 0, 0, 0])).then(() => "yes", (e) => e.name)`

// The relaxation of one page stays on that page in both directions of a client
// navigation: going in, the page loads for real and gets it; going out, the
// next page loads for real and does not keep it (#341).
func TestUIRelaxedPolicyStaysOnThePage(t *testing.T) {
	run(t, func(s *uitest.Session) {
		wants := func(step, want string) {
			s.Eval(compilesWasm+`.then((r) => { window.__wasm = r; })`, nil)
			s.WaitJS(step, `window.__wasm === "`+want+`"`)
		}
		s.Navigate("/fluxos/nav")
		wants("the page before does not compile wasm", "CompileError")
		s.Click("#ir-wasm")
		s.WantText("#regiao h1", "Page with wasm")
		wants("the page that asked compiles wasm", "yes")
		s.Click("#voltar")
		s.WantText("#regiao h1", "Page A")
		wants("the page after does not compile wasm", "CompileError")
	})
}

// The full-screen page of examples/blog: isolated, with a module worker that
// runs WebAssembly, and the canvas in place of the fallback.
func TestUIIsolatedPageRunsWorkerAndWasm(t *testing.T) {
	uitest.RequireBrowsers(t)
	uitest.RunWith(t, "../examples/blog", uitest.Config{Env: env}, func(s *uitest.Session) {
		s.Navigate("/tela")
		s.WaitJS("the worker answered, isolated, and the canvas took over",
			`document.querySelector(".tela").dataset.isolada === "true" && !document.querySelector(".tela canvas").hidden`)
		s.WaitJS("the fallback is gone", `getComputedStyle(document.querySelector(".tela-reserva")).display === "none"`)
		if v := s.CSPViolations(); len(v) > 0 {
			s.Fail(uitest.Failure{Step: "CSP /tela", Want: "no violation", Got: strings.Join(v, "; "),
				Fix: "the page has to ask for what it uses: AllowWasm, and Config.Workers for the worker"})
		}
	})
}

// A WebSocket of the page's own host passes the default policy — connect-src
// 'self' covers ws: and wss: — and the frames arrive at the pace of the server
// (#339, #340).
func TestUIWebSocketUnderTheDefaultPolicy(t *testing.T) {
	uitest.RequireBrowsers(t)
	uitest.RunWith(t, "../examples/tempo-real", uitest.Config{Env: env}, func(s *uitest.Session) {
		s.Navigate("/")
		s.Fill("#nome", "ana")
		s.Click("button")
		s.WantText("[data-estado]", "1 na arena")
		s.WaitJS("the steps keep coming", `Number(document.querySelector("[data-trilha-island]").dataset.passo) > 30`)
		if v := s.CSPViolations(); len(v) > 0 {
			s.Fail(uitest.Failure{Step: "CSP", Want: "no violation", Got: strings.Join(v, "; "),
				Fix: "connect-src 'self' does not cover ws: in this engine: add the wss:// address with Security.CSPExtra"})
		}
	})
}

// An island bundled from npm: the page fetches every piece with the version of
// its content, the one behind import() only when somebody asks, and all of it
// passes the default policy (#338). An engine without WebGL has to say so.
func TestUIBundledIslandLoadsItsPieces(t *testing.T) {
	uitest.RequireBrowsers(t)
	uitest.RunWith(t, "../examples/ilha-empacotada", uitest.Config{Env: env}, func(s *uitest.Session) {
		s.Navigate("/")
		s.WaitJS("the island mounted", `!document.querySelector("[data-estado]").textContent.includes("JavaScript")`)
		const pieces = `performance.getEntriesByType("resource").map((e) => e.name).filter((n) => n.includes("/islands/"))`
		s.WaitJS("the light is not fetched yet", `!`+pieces+`.some((n) => n.includes("/luz-"))`)
		var draws bool
		s.Eval(`!document.querySelector("canvas").hidden`, &draws)
		if draws {
			s.Click("button")
			s.WantText("[data-estado]", "Com luz.")
			s.WaitJS("the light came on demand", pieces+`.some((n) => n.includes("/luz-"))`)
			s.WaitJS("the model arrived", `document.querySelector("[data-trilha-island]").dataset.modelo === "pronto"`)
			// An engine may write a line for the preload and another for who used
			// it: what counts is that only one of them came over the network.
			var models []string
			s.Eval(`performance.getEntriesByType("resource").filter((e) => e.name.includes("/modelos/")).map((e) => (e.transferSize > 0 ? "network " : "cache ") + e.initiatorType + " " + e.name)`, &models)
			for _, ext := range []string{"gltf", "bin", "png"} {
				n := 0
				for _, m := range models {
					if strings.HasPrefix(m, "network ") && strings.Contains(m, "."+ext) {
						n++
					}
					if !strings.Contains(m, "?v=") {
						n = -1 << 10
					}
				}
				if n != 1 {
					s.Fail(uitest.Failure{Step: "the model and what it refers to have a version and came once", Want: "one ." + ext + " from the network, and ?v= in all", Got: strings.Join(models, "\n"),
						Fix: "the loader has to ask for the addresses of island.asset and island.assetURL"})
				}
			}
		} else {
			s.WantText("[data-estado]", "Seu navegador não tem aceleração gráfica.")
		}
		s.WaitJS("every piece has its version", pieces+`.length > 1 && `+pieces+`.every((n) => n.includes("?v="))`)
		if v := s.CSPViolations(); len(v) > 0 {
			s.Fail(uitest.Failure{Step: "CSP", Want: "no violation", Got: strings.Join(v, "; "),
				Fix: "a bundled island needs nothing beyond script-src 'self'"})
		}
	})
}

// The island runs the same Go package as the route, compiled to WebAssembly,
// and both arrive at the same bits (#342).
func TestUIGoIslandAgreesWithTheServer(t *testing.T) {
	uitest.RequireBrowsers(t)
	build := exec.Command("go", "run", "github.com/emersonjoe/trilha/cmd/trilha", "wasm", "build")
	build.Dir = "../examples/ilha-go"
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("trilha wasm build: %v\n%s", err, out)
	}
	uitest.RunWith(t, "../examples/ilha-go", uitest.Config{Env: env}, func(s *uitest.Session) {
		s.Navigate("/")
		s.WantText("[data-estado]", "Pronto.")
		for i := 0; i < 2; i++ {
			s.Eval(`(document.querySelector("[data-estado]").textContent = "", 0)`, nil)
			s.Click("button")
			s.WantText("[data-estado]", "O servidor confirmou.")
		}
		s.WaitJS("the .wasm has its version", `performance.getEntriesByType("resource").some((e) => e.name.includes("/wasm/sim.wasm?v="))`)
		if v := s.CSPViolations(); len(v) > 0 {
			s.Fail(uitest.Failure{Step: "CSP", Want: "no violation", Got: strings.Join(v, "; "), Fix: "the page asks for WebAssembly with c.AllowWasm()"})
		}
	})
}
