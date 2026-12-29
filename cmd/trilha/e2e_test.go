package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/emersonjoe/trilha/ai/mcp"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestE2E runs `trilha new`, `trilha build` and boots the binary.
func TestE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en") // messages asserted below are English; pt is checked at the end
	cli := buildCLI(t, repo, tmp)

	proj := filepath.Join(tmp, "meu-app")
	out := run(t, tmp, cli, "new", proj, "--module", "example.com/meu-app", "--trilha-dir", repo)
	if !strings.Contains(out, "project created") {
		t.Fatal(out)
	}
	for _, f := range []string{"go.mod", "trilha_gen.go", "app/page.go", "app/layout.go", "app/api/hello/route.go", "public/style.css", "public/ui.css", "public/ui.theme.css", "public/ui.js", ".gitignore", ".github/workflows/ci.yml", ".github/dependabot.yml"} {
		if _, err := os.Stat(filepath.Join(proj, f)); err != nil {
			t.Fatalf("missing %s", f)
		}
	}
	out = run(t, proj, cli, "routes")
	if !strings.Contains(out, "/api/hello") || !strings.Contains(out, "app/page.go") {
		t.Fatal(out)
	}
	// trilha dev stays on this machine unless told otherwise (#318).
	if out, _ := runErr(t, proj, cli, "dev", "-h"); !strings.Contains(out, `"127.0.0.1:3000"`) {
		t.Fatal(out)
	}
	// trilha ui: no-op on a fresh project; keeps the theme; refuses edited kit files without --force.
	if out := run(t, proj, cli, "ui"); !regexp.MustCompile(`ui\.css\s+kept`).MatchString(out) {
		t.Fatal(out)
	}
	theme := filepath.Join(proj, "public", "ui.theme.css")
	css := filepath.Join(proj, "public", "ui.css")
	os.WriteFile(theme, []byte(":root{--primary:red}"), 0o644)
	os.WriteFile(css, []byte("/* edited */"), 0o644)
	uiCmd := exec.Command(cli, "ui")
	uiCmd.Dir = proj
	if out, err := uiCmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "modified locally") {
		t.Fatal(string(out), err)
	} else if b, _ := os.ReadFile(css); string(b) != "/* edited */" {
		t.Fatal("must not overwrite without --force")
	}
	if out := run(t, proj, cli, "ui", "--force"); !regexp.MustCompile(`ui\.css\s+updated`).MatchString(out) || !strings.Contains(out, "your theme") {
		t.Fatal(out)
	}
	if b, _ := os.ReadFile(theme); string(b) != ":root{--primary:red}" {
		t.Fatal("theme must be preserved")
	}
	// trilha ui describe: the catalogue ships with the CLI, so it answers from
	// tmp — outside any project — and the name is read as it is typed.
	out = run(t, tmp, cli, "ui", "describe")
	if !strings.Contains(out, "forms") || !strings.Contains(out, "Field") || !strings.Contains(out, "components.") {
		t.Fatal(out)
	}
	for _, name := range []string{"Field", "field", "ui.Field"} {
		out = run(t, tmp, cli, "ui", "describe", name)
		if !strings.Contains(out, "ui.Field(id, label string") || !strings.Contains(out, "example:") || !strings.Contains(out, "see:") {
			t.Fatalf("describe %s = %s", name, out)
		}
	}
	out = run(t, tmp, cli, "ui", "describe", "Field", "--json")
	var comp struct{ Name, Signature, Summary string }
	if err := json.Unmarshal([]byte(out), &comp); err != nil || comp.Name != "Field" || comp.Summary == "" {
		t.Fatalf("describe --json = %s (%v)", out, err)
	}
	out = run(t, tmp, cli, "ui", "describe", "--json")
	var all []struct{ Name, Kind, Group string }
	if err := json.Unmarshal([]byte(out), &all); err != nil || len(all) < 50 {
		t.Fatalf("catalog = %d components (%v)", len(all), err)
	}
	out = run(t, tmp, cli, "ui", "components", "--json")
	var components []struct{ Name, Kind, Group string }
	if err := json.Unmarshal([]byte(out), &components); err != nil || len(components) != len(all) {
		t.Fatalf("components = %d entries (%v), want %d", len(components), err, len(all))
	}
	out = run(t, tmp, cli, "ui", "icons", "--json")
	var icons []string
	if err := json.Unmarshal([]byte(out), &icons); err != nil || len(icons) < 20 || !strings.Contains(" "+strings.Join(icons, " ")+" ", " check ") {
		t.Fatalf("icons = %d entries (%v): %s", len(icons), err, out)
	}
	out = run(t, tmp, cli, "inspect", "api", "ui.FormError")
	if !strings.Contains(out, "ui.FormError(") || !strings.Contains(out, "accessible summary") {
		t.Fatalf("inspect api = %s", out)
	}
	descCmd := exec.Command(cli, "ui", "describe", "Fild")
	descCmd.Dir = tmp
	if out, err := descCmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "did you mean: Field") {
		t.Fatal(string(out), err)
	}
	// trilha agents: opt-in, so `trilha new` above left nothing behind.
	agents := filepath.Join(proj, "AGENTS.md")
	if _, err := os.Stat(agents); err == nil {
		t.Fatal("trilha new must not write AGENTS.md by default")
	}
	if out := run(t, proj, cli, "agents"); !strings.Contains(out, "AGENTS.md") || !strings.Contains(out, "CLAUDE.md") {
		t.Fatal(out)
	}
	if b, _ := os.ReadFile(agents); !strings.Contains(string(b), "trilha gen") {
		t.Fatalf("AGENTS.md = %s", b)
	}
	if out := run(t, proj, cli, "agents"); !regexp.MustCompile(`AGENTS\.md\s+kept`).MatchString(out) {
		t.Fatal(out)
	}
	b, _ := os.ReadFile(agents)
	os.WriteFile(agents, append(b, []byte("\n## our own rules\n")...), 0o644)
	agCmd := exec.Command(cli, "agents")
	agCmd.Dir = proj
	if out, err := agCmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "modified locally") {
		t.Fatal(string(out), err)
	} else if b, _ := os.ReadFile(agents); !strings.Contains(string(b), "our own rules") {
		t.Fatal("must not overwrite AGENTS.md without --force")
	}
	if out := run(t, proj, cli, "agents", "--force"); !regexp.MustCompile(`AGENTS\.md\s+updated`).MatchString(out) {
		t.Fatal(out)
	}
	// A project scaffolded with --agents already has both files.
	withAI := filepath.Join(tmp, "com-agentes")
	run(t, tmp, cli, "new", withAI, "--trilha-dir", repo, "--no-tidy", "--agents")
	for _, f := range []string{"AGENTS.md", "CLAUDE.md"} {
		if _, err := os.Stat(filepath.Join(withAI, f)); err != nil {
			t.Fatalf("new --agents missing %s", f)
		}
	}
	os.Remove(agents)
	os.Remove(filepath.Join(proj, "CLAUDE.md"))
	// #346: a marked folder stays out of the binary, which carries its list.
	os.MkdirAll(filepath.Join(proj, "public", "pesados"), 0o755)
	os.WriteFile(filepath.Join(proj, "public", "pesados", ".external"), nil, 0o644)
	os.WriteFile(filepath.Join(proj, "public", "pesados", "a.glb"), []byte("content that is too heavy to embed"), 0o644)
	run(t, proj, cli, "build", "-o", "bin/app")
	if b, _ := os.ReadFile(filepath.Join(proj, exeName("bin/app"))); !bytes.Contains(b, []byte("/pesados/a.glb")) || bytes.Contains(b, []byte("content that is too heavy")) {
		t.Fatal("the marked folder: the binary has the files, or lacks the manifest")
	}
	os.RemoveAll(filepath.Join(proj, "public", "pesados"))
	run(t, proj, cli, "build", "-o", "bin/app")
	os.Setenv("TRILHA_SECRET", strings.Repeat("s", 32))
	if out := run(t, proj, cli, "audit", "--no-vuln"); !strings.Contains(out, "✓ TRILHA_SECRET set") || !strings.Contains(out, "✓ trilha_gen.go up to date") {
		t.Fatal(out)
	}
	os.Unsetenv("TRILHA_SECRET")
	// #18: gen --check is the one line a CI needs to catch a stale trilha_gen.go.
	if out := run(t, proj, cli, "gen", "--check"); !strings.Contains(out, "up to date") {
		t.Fatal(out)
	}
	os.MkdirAll(filepath.Join(proj, "app", "nova"), 0o755)
	page := "package nova\n\nimport (\n\t\"github.com/emersonjoe/trilha\"\n\t\"github.com/emersonjoe/trilha/h\"\n)\n\nfunc Page(c *trilha.Ctx) (h.Node, error) { return h.P(h.Text(\"nova\")), nil }\n"
	os.WriteFile(filepath.Join(proj, "app", "nova", "page.go"), []byte(page), 0o644)
	checkCmd := exec.Command(cli, "gen", "--check")
	checkCmd.Dir = proj
	if out, err := checkCmd.CombinedOutput(); err == nil {
		t.Fatalf("a route missing from trilha_gen.go must fail: %s", out)
	} else if !strings.Contains(string(out), "out of date") || !strings.Contains(string(out), "/nova") {
		t.Fatalf("the diff must show what is missing: %s", out)
	}
	os.RemoveAll(filepath.Join(proj, "app", "nova"))
	run(t, proj, cli, "gen", "--check")

	// #48: check is the single gate — the steps in order, in one command —
	// and #47: ctx is the map of the project, in one read.
	os.Setenv("TRILHA_SECRET", strings.Repeat("s", 32))
	if out := run(t, proj, cli, "check"); !strings.Contains(out, "✓ gen") || !strings.Contains(out, "✓ test") || !strings.Contains(out, "– openapi") {
		t.Fatal(out)
	}
	os.MkdirAll(filepath.Join(proj, "app", "nova"), 0o755)
	os.WriteFile(filepath.Join(proj, "app", "nova", "page.go"), []byte(page), 0o644)
	staleCheck := exec.Command(cli, "check", "--json")
	staleCheck.Dir = proj
	raw, err := staleCheck.Output() // the report goes to stdout; the failure line, to stderr
	if err == nil {
		t.Fatalf("a route added and not generated must fail check: %s", raw)
	}
	// Spec 161: the machine form is one status and the failures, each with
	// the code that teaches it, the hint and the doc page.
	var report struct {
		Status   string `json:"status"`
		Failures []struct {
			Tool, Code, File, Message, Hint, Doc string
			Line                                 int
		} `json:"failures"`
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatalf("check --json must write JSON: %v\n%s", err, raw)
	}
	if report.Status != "fail" || len(report.Failures) == 0 {
		t.Fatalf("%s", raw)
	}
	f := report.Failures[0]
	if f.Code != "E_DUPLICATE_PARAM" && !strings.Contains(f.Hint, "trilha gen") {
		t.Fatalf("the failure must carry its hint: %s", raw)
	}
	if !strings.HasPrefix(f.Doc, "/docs/errors/") {
		t.Fatalf("the failure must carry its doc page: %s", raw)
	}
	if out := run(t, proj, cli, "check", "--fix"); !strings.Contains(out, "gen (fixed)") {
		t.Fatal(out)
	}
	ctxOut := run(t, proj, cli, "ctx")
	for _, want := range []string{"## Routes", "/api/hello", "/nova"} {
		if !strings.Contains(ctxOut, want) {
			t.Fatalf("ctx without %q:\n%s", want, ctxOut)
		}
	}
	var mapa struct {
		Module string `json:"module"`
		Routes []struct {
			Pattern string `json:"pattern"`
		} `json:"routes"`
	}
	if err := json.Unmarshal([]byte(run(t, proj, cli, "ctx", "--json")), &mapa); err != nil {
		t.Fatalf("ctx --json must write JSON: %v", err)
	}
	if mapa.Module != "example.com/meu-app" || len(mapa.Routes) < 2 {
		t.Fatalf("%+v", mapa)
	}
	views := exec.Command(cli, "ctx", "--routes", "--types")
	views.Dir = proj
	if out, err := views.CombinedOutput(); err == nil || !strings.Contains(string(out), "choose one") {
		t.Fatalf("two views at once must be refused: %s", out)
	}
	os.Unsetenv("TRILHA_SECRET")
	os.RemoveAll(filepath.Join(proj, "app", "nova"))
	run(t, proj, cli, "gen")

	// #75: /.well-known/ is the one dot folder that becomes a route — and it has
	// to compile, since the Go tool does not match its import path in ./... .
	wk := filepath.Join(proj, "app", ".well-known", "security.txt")
	os.MkdirAll(wk, 0o755)
	os.WriteFile(filepath.Join(wk, "route.go"),
		[]byte("package security\n\nimport \"github.com/emersonjoe/trilha\"\n\nfunc GET(c *trilha.Ctx) error { return c.Text(200, \"Contact: mailto:x@example.com\\n\") }\n"), 0o644)
	run(t, proj, cli, "gen")
	if out := run(t, proj, cli, "routes"); !strings.Contains(out, "/.well-known/security.txt") {
		t.Fatalf("the .well-known route must be listed: %s", out)
	}
	run(t, proj, cli, "build", "-o", "bin/app")
	os.RemoveAll(filepath.Join(proj, "app", ".well-known"))

	// Every other dot folder still disappears, but it says so instead of
	// answering 404 later.
	os.MkdirAll(filepath.Join(proj, "app", ".oauth"), 0o755)
	os.WriteFile(filepath.Join(proj, "app", ".oauth", "route.go"),
		[]byte("package oauth\n\nimport \"github.com/emersonjoe/trilha\"\n\nfunc GET(c *trilha.Ctx) error { return c.Text(200, \"x\") }\n"), 0o644)
	hidden := exec.Command(cli, "gen")
	hidden.Dir = proj
	if out, err := hidden.CombinedOutput(); err == nil {
		t.Fatalf("a route inside a dot folder must not pass in silence: %s", out)
	} else if !strings.Contains(string(out), "app/.oauth/route.go") || !strings.Contains(string(out), ".well-known") {
		t.Fatalf("the error must name the file and the exception: %s", out)
	}
	os.RemoveAll(filepath.Join(proj, "app", ".oauth"))
	run(t, proj, cli, "gen")

	run(t, proj, cli, "export", "-o", "out")
	for _, f := range []string{"out/index.html", "out/404.html", "out/style.css", "out/.trilha-export"} {
		if _, err := os.Stat(filepath.Join(proj, f)); err != nil {
			t.Fatalf("export missing %s", f)
		}
	}
	if _, err := os.Stat(filepath.Join(proj, "out", "api")); err == nil {
		t.Fatal("api must not be exported")
	}

	// #31: the document comes out of the routes, and --check is the line that
	// keeps it from drifting from them.
	doc := run(t, proj, cli, "openapi", "-o", "-")
	var parsed map[string]any
	if err := json.Unmarshal([]byte(doc), &parsed); err != nil {
		t.Fatalf("openapi -o - must write JSON: %v\n%s", err, doc)
	}
	if parsed["openapi"] != "3.1.0" {
		t.Fatal(doc)
	}
	if _, ok := parsed["paths"].(map[string]any)["/api/hello"]; !ok {
		t.Fatal("the scaffolded API route is missing:", doc)
	}
	if out := run(t, proj, cli, "openapi"); !strings.Contains(out, "openapi.json") {
		t.Fatal(out)
	}
	if out := run(t, proj, cli, "openapi", "--check"); !strings.Contains(out, "up to date") {
		t.Fatal(out)
	}
	os.MkdirAll(filepath.Join(proj, "app", "api", "novo"), 0o755)
	route := "package novo\n\nimport (\n\t\"net/http\"\n\n\t\"github.com/emersonjoe/trilha\"\n)\n\n// GET answers nothing useful.\nfunc GET(c *trilha.Ctx) error { return c.JSON(http.StatusOK, map[string]string{}) }\n"
	os.WriteFile(filepath.Join(proj, "app", "api", "novo", "route.go"), []byte(route), 0o644)
	staleCmd := exec.Command(cli, "openapi", "--check")
	staleCmd.Dir = proj
	if out, err := staleCmd.CombinedOutput(); err == nil {
		t.Fatalf("a route missing from openapi.json must fail: %s", out)
	} else if !strings.Contains(string(out), "out of date") {
		t.Fatalf("%s", out)
	}
	os.RemoveAll(filepath.Join(proj, "app", "api", "novo"))
	os.Remove(filepath.Join(proj, "openapi.json"))

	// #36: generate writes the folder the convention asks for, refuses to
	// overwrite and refuses page + route in the same folder.
	if out := run(t, proj, cli, "generate", "page", "/blog/{slug}"); !strings.Contains(out, "app/blog/slug_/page.go") || !strings.Contains(out, "/blog/{slug}") {
		t.Fatal(out)
	}
	if b, _ := os.ReadFile(filepath.Join(proj, "trilha_gen.go")); !strings.Contains(string(b), "/blog/{slug}") {
		t.Fatal("generate must leave trilha_gen.go up to date")
	}
	// #347: a page without the frame of the site compiles and stands alone.
	run(t, proj, cli, "generate", "page", "/jogar", "--bare")
	if b, _ := os.ReadFile(filepath.Join(proj, "app", "jogar", "page.go")); !strings.Contains(string(b), "c.Bare()") {
		t.Fatalf("--bare: %s", b)
	}
	run(t, proj, "go", "vet", "./app/jogar")
	os.RemoveAll(filepath.Join(proj, "app", "jogar"))
	run(t, proj, cli, "gen")
	again := exec.Command(cli, "generate", "page", "/blog/{slug}")
	again.Dir = proj
	if out, err := again.CombinedOutput(); err == nil || !strings.Contains(string(out), "--force") {
		t.Fatalf("generating twice must refuse and point at --force: %s", out)
	}
	conflict := exec.Command(cli, "generate", "route", "/blog/{slug}")
	conflict.Dir = proj
	if out, err := conflict.CombinedOutput(); err == nil || !strings.Contains(string(out), "never both") {
		t.Fatalf("page + route in the same folder must be refused: %s", out)
	}
	run(t, proj, cli, "generate", "route", "/api/itens/{id}")
	run(t, proj, cli, "generate", "component", "Aviso")
	for _, f := range []string{"app/api/itens/id_/route.go", "internal/components/aviso.go"} {
		if _, err := os.Stat(filepath.Join(proj, f)); err != nil {
			t.Fatalf("generate missing %s", f)
		}
	}
	unknown := exec.Command(cli, "generate", "layout", "/x")
	unknown.Dir = proj
	if out, err := unknown.CombinedOutput(); err == nil || !strings.Contains(string(out), "unknown kind") {
		t.Fatalf("only page, route and component: %s", out)
	}
	// The whole point of a skeleton is that it compiles before you touch it.
	run(t, proj, "go", "build", "./...")
	os.RemoveAll(filepath.Join(proj, "app", "blog"))
	os.RemoveAll(filepath.Join(proj, "app", "api", "itens"))
	os.RemoveAll(filepath.Join(proj, "internal"))
	run(t, proj, cli, "gen")

	// Boot the binary from a different directory: public/ must be embedded.
	port := freePort(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	bin := exec.CommandContext(ctx, exeName(filepath.Join(proj, "bin", "app")))
	bin.Dir = tmp
	bin.Env = append(os.Environ(), "PORT="+strconv.Itoa(port), "TRILHA_ENV=prod")
	bin.Stdout, bin.Stderr = io.Discard, io.Discard
	if err := bin.Start(); err != nil {
		t.Fatal(err)
	}
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	body := waitGet(t, base+"/")
	if !strings.Contains(body, "Hello, meu-app!") || !strings.Contains(body, `<html lang="en">`) || strings.Contains(body, "_trilha/events") {
		t.Fatal(body)
	}
	if !strings.Contains(body, `href="/ui.css?v=`) || !strings.Contains(body, "ui-card") {
		t.Fatal("ui kit missing in page:", body)
	}
	if b := waitGet(t, base+"/ui.css"); !strings.Contains(b, ".ui-btn") {
		t.Fatal("public not embedded:", b)
	}
	if b := waitGet(t, base+"/api/hello"); !strings.Contains(b, `"hello":"meu-app"`) {
		t.Fatal(b)
	}
	if b := waitGet(t, base+"/nada"); !strings.Contains(b, "404") {
		t.Fatal(b)
	}

	// Portuguese: CLI messages follow TRILHA_LANG; --lang picks the scaffold texts.
	t.Setenv("TRILHA_LANG", "pt_BR")
	if out := run(t, proj, cli, "routes"); !strings.Contains(out, "MÉTODOS") {
		t.Fatal(out)
	}
	projPT := filepath.Join(tmp, "app-pt")
	out = run(t, tmp, cli, "new", projPT, "--module", "example.com/app-pt", "--trilha-dir", repo, "--no-tidy")
	if !strings.Contains(out, "projeto criado") {
		t.Fatal(out)
	}
	if b, _ := os.ReadFile(filepath.Join(projPT, "app", "page.go")); !strings.Contains(string(b), "Olá, app-pt!") {
		t.Fatal("--lang default must follow the CLI language:", string(b))
	}
	// The layout writes the locale of the request (#270) and setup.go says
	// which one that is by default: the project's language.
	if b, _ := os.ReadFile(filepath.Join(projPT, "app", "layout.go")); !strings.Contains(string(b), `h.Lang(c.Locale())`) {
		t.Fatal(string(b))
	}
	if b, _ := os.ReadFile(filepath.Join(projPT, "app", "setup.go")); !strings.Contains(string(b), `cfg.Locales = []string{"pt-BR"}`) {
		t.Fatal(string(b))
	}
	// Explicit --lang en wins over TRILHA_LANG.
	projEN := filepath.Join(tmp, "app-en")
	run(t, tmp, cli, "new", projEN, "--module", "example.com/app-en", "--trilha-dir", repo, "--no-tidy", "--lang", "en")
	if b, _ := os.ReadFile(filepath.Join(projEN, "app", "page.go")); !strings.Contains(string(b), "Hello, app-en!") {
		t.Fatal(string(b))
	}
	bad := exec.Command(cli, "new", filepath.Join(tmp, "x"), "--lang", "fr", "--no-tidy")
	bad.Dir = tmp
	if out, err := bad.CombinedOutput(); err == nil || !strings.Contains(string(out), "--lang deve ser en ou pt") {
		t.Fatal(string(out), err)
	}
}

// buildCLI compiles the CLI into tmp and gives back the path that runs it.
// It exists so that no test has to remember exeName: on Windows a binary
// without the extension is one exec.LookPath refuses, and four tests added at
// once forgot it, which is the sign that the knowledge belongs here and not in
// every caller. The windows job is what caught them.
func buildCLI(t *testing.T, repo, tmp string) string {
	t.Helper()
	cli := exeName(filepath.Join(tmp, "trilha-cli"))
	run(t, repo, "go", "build", "-o", cli, "./cmd/trilha")
	return cli
}

func run(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return string(out)
}

// runErr is run for a command that is supposed to fail: it hands back the
// output and the error instead of ending the test.
func runErr(t *testing.T, dir, name string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func freePort(t *testing.T) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func waitGet(t *testing.T, url string) string {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			return string(b)
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", url)
	return ""
}

// TestEmbeddedAppE2E is issue #51 end to end: an app that lives inside a binary
// that already exists. What it proves is that the generated file needs no
// hand-written copy — `gen --check`, the thing that catches a route added and
// not generated, keeps working for a project shaped like this.
func TestEmbeddedAppE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en")
	cli := buildCLI(t, repo, tmp)

	host := filepath.Join(tmp, "farol")
	crm := filepath.Join(host, "internal", "crm")
	mustWrite(t, filepath.Join(host, "go.mod"), "module example.com/farol\n\ngo 1.22\n\nrequire github.com/emersonjoe/trilha v0.0.0\n\nreplace github.com/emersonjoe/trilha => "+repo+"\n")
	mustWrite(t, filepath.Join(host, "main.go"), `package main

import (
	"net/http"
	"os"

	"example.com/farol/internal/crm"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/antigo", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("o roteador antigo")) })
	mux.Handle("/", crm.NewApp().Handler())
	http.ListenAndServe("127.0.0.1:"+os.Getenv("PORT"), mux)
}
`)
	mustWrite(t, filepath.Join(crm, "crm.go"), "package crm\n\n// Nome is the module the host already had.\nconst Nome = \"crm\"\n")
	mustWrite(t, filepath.Join(crm, "app", "contatos", "page.go"), `package contatos

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
)

func Page(c *trilha.Ctx) (h.Node, error) { return h.P(h.Text("contatos do crm")), nil }
`)

	// gen adopts the package the directory declares: no flag, nothing to remember.
	out := run(t, crm, cli, "gen")
	if !strings.Contains(out, "trilha_gen.go") {
		t.Fatal(out)
	}
	src, err := os.ReadFile(filepath.Join(crm, "trilha_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "package crm\n") || !strings.Contains(string(src), "func NewApp() *trilha.App") {
		t.Fatalf("generated file is not importable by the host:\n%s", src)
	}
	if strings.Contains(string(src), "func main()") {
		t.Fatalf("generated func main() inside a package the host imports:\n%s", src)
	}
	if out := run(t, crm, cli, "gen", "--check"); !strings.Contains(out, "up to date") {
		t.Fatal(out)
	}

	// dev and build say what runs this app instead of failing at `go run`.
	for _, cmd := range []string{"dev", "build"} {
		c := exec.Command(cli, cmd)
		c.Dir = crm
		out, err := c.CombinedOutput()
		if err == nil {
			t.Fatalf("trilha %s accepted an embedded app:\n%s", cmd, out)
		}
		if !strings.Contains(string(out), "package crm") || !strings.Contains(string(out), "NewApp().Handler()") {
			t.Fatalf("trilha %s does not say what runs the app:\n%s", cmd, out)
		}
	}

	// The host binary compiles with the app inside it and serves both routers.
	bin := exeName(filepath.Join(tmp, "farol-bin"))
	run(t, host, "go", "build", "-o", bin, ".")
	port := freePort(t)
	srv := exec.Command(bin)
	srv.Dir = host
	srv.Env = append(os.Environ(), "PORT="+strconv.Itoa(port), "TRILHA_ENV=dev")
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = srv.Process.Kill() }()
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	if body := waitGet(t, base+"/antigo"); !strings.Contains(body, "o roteador antigo") {
		t.Fatalf("host route: %s", body)
	}
	if body := waitGet(t, base+"/contatos"); !strings.Contains(body, "contatos do crm") {
		t.Fatalf("embedded route: %s", body)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestGenerateContratoE2E is issue #49 end to end: what the flags write has to
// compile and pass trilha check with nobody editing it. It is the only place
// that proves the skeleton and the test it generates agree on the status.
func TestGenerateContratoE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en")
	// The audit step of check reads the environment, and a missing secret is
	// about this machine, not about what generate wrote.
	t.Setenv("TRILHA_SECRET", "um-segredo-de-teste-com-mais-de-32-bytes")
	cli := buildCLI(t, repo, tmp)

	proj := filepath.Join(tmp, "loja")
	run(t, tmp, cli, "new", proj, "--module", "example.com/loja", "--trilha-dir", repo)

	out := run(t, proj, cli, "generate", "route", "/api/itens/{id}", "--methods", "GET,POST", "--bind", "Item")
	if !strings.Contains(out, "app/api/itens/id_/route.go") || !strings.Contains(out, "/api/itens/{id}") {
		t.Fatal(out)
	}
	run(t, proj, cli, "generate", "page", "/painel/contato", "--form", "Contact", "--layout", "app/painel/layout.go")
	if _, err := os.Stat(filepath.Join(proj, "app", "painel", "layout.go")); err != nil {
		t.Fatal("--layout must write the layout that is missing:", err)
	}
	run(t, proj, cli, "generate", "test", "/api/itens/{id}")
	run(t, proj, cli, "generate", "test", "/painel/contato")

	// The whole point: no edit between generating and the gate being green.
	if out := run(t, proj, cli, "check"); !strings.Contains(out, "test") {
		t.Fatal(out)
	}

	// A type the project already declares is imported, not declared twice.
	run(t, proj, cli, "generate", "route", "/api/itens", "--methods", "POST", "--bind", "Item")
	b, err := os.ReadFile(filepath.Join(proj, "app", "api", "itens", "route.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"example.com/loja/app/api/itens/id_"`) || strings.Contains(string(b), "type Item struct") {
		t.Fatal("the type that already exists is imported, not declared again:\n" + string(b))
	}

	// A method route.go could not export is a refusal, and it writes nothing.
	bad := exec.Command(cli, "generate", "route", "/api/x", "--methods", "TRACE")
	bad.Dir = proj
	if out, err := bad.CombinedOutput(); err == nil || !strings.Contains(string(out), "TRACE") {
		t.Fatal(string(out), err)
	}
	if _, err := os.Stat(filepath.Join(proj, "app", "api", "x")); err == nil {
		t.Fatal("a refusal must not leave a folder behind")
	}
}

// chavesRevogarTest is issue #216 end to end: it extracts the revoke form
// exactly as ui.APIKeysTable drew it — whatever fields that turns out to be —
// and posts those, rather than a hand-picked set that would have missed the
// action field the button used to leave out.
const chavesRevogarTest = `package main

import (
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/emersonjoe/trilha"
)

func TestChavesRevogarPeloFormularioDaTela(t *testing.T) {
	t.Setenv("TRILHA_ENV", "prod")
	t.Setenv("TRILHA_SECRET", "a-test-secret-with-more-than-32-bytes!!")
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	c := trilha.NewTestClient(t, newApp())

	c.PostForm("/chaves", url.Values{"nome": {"integracao"}}).WantStatus(http.StatusSeeOther)

	tela := c.Get("/chaves").WantStatus(http.StatusOK).Body.String()
	corpo := regexp.MustCompile("(?s)<tbody>(.*)</tbody>").FindStringSubmatch(tela)
	if corpo == nil {
		t.Fatalf("a chave criada não aparece na tabela:\n%s", tela)
	}
	campos := url.Values{}
	for _, m := range regexp.MustCompile("<input type=\"hidden\" name=\"([^\"]+)\" value=\"([^\"]*)\">").FindAllStringSubmatch(corpo[1], -1) {
		campos.Set(m[1], m[2])
	}
	if campos.Get("id") == "" {
		t.Fatalf("a tela não desenhou o campo id do formulário de revogar:\n%s", corpo[1])
	}
	c.PostForm("/chaves", campos).WantStatus(http.StatusSeeOther)

	depois := c.Get("/chaves").WantStatus(http.StatusOK).Body.String()
	if !strings.Contains(depois, "revoked") {
		t.Fatalf("a chave não foi revogada:\n%s", depois)
	}
	if strings.Count(depois, "integracao") != 1 {
		t.Fatalf("o formulário de revogar criou outra chave:\n%s", depois)
	}
}
`

// TestAddE2E is issue #116 end to end: every recipe, applied to a project
// nobody has touched, and `trilha check` green afterwards.
//
// This is the guarantee that decides whether recipes age well. One that broke
// quietly is worse than no recipe at all, because whoever ran it already has
// its code inside their project — so the CI applies each of them for real.
func TestAddE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en")
	t.Setenv("TRILHA_SECRET", "um-segredo-de-teste-com-mais-de-32-bytes")
	cli := buildCLI(t, repo, tmp)

	proj := filepath.Join(tmp, "loja")
	run(t, tmp, cli, "new", proj, "--module", "example.com/loja", "--trilha-dir", repo)

	// The listing is how anybody finds out a recipe exists.
	lista := run(t, proj, cli, "add")
	for _, nome := range []string{"admin", "approvals", "audit", "api-keys", "billing", "blob", "channel-whatsapp", "connections", "login", "mail", "notify", "permissions", "profile", "public-lookup", "pwa", "pwa-offline", "search", "settings", "share-link", "tasks", "tenant", "users", "webhooks"} {
		if !strings.Contains(lista, nome) {
			t.Fatalf("`trilha add` does not list %s:\n%s", nome, lista)
		}
	}

	// A recipe written on top of another refuses before it writes anything:
	// half a recipe in a project is worse than none, because now there are
	// files to delete before trying again.
	if out, err := runErr(t, proj, cli, "add", "users"); err == nil {
		t.Fatalf("add users wrote without login:\n%s", out)
	} else if !strings.Contains(out, "login") {
		t.Fatalf("the refusal does not say what to run first:\n%s", out)
	}

	// Every recipe into the same project: they have to coexist, because a
	// project that wants one usually wants two.
	for _, nome := range []string{"audit", "settings", "api-keys", "login", "users", "permissions", "profile", "public-lookup", "webhooks", "tasks", "mail", "blob", "share-link", "tenant", "approvals", "search", "connections", "channel-whatsapp", "pwa", "pwa-offline", "billing", "notify", "admin"} {
		out := run(t, proj, cli, "add", nome)
		if !strings.Contains(out, "  + ") {
			t.Fatalf("add %s wrote nothing:\n%s", nome, out)
		}
	}

	// #216: the revoke button ui.APIKeysTable draws only carries the fields it
	// itself writes into the row — nothing here is completed by hand, because
	// that is exactly what let the missing "action" field through before: a
	// test that adds it manually never notices the button itself never sent
	// it. api-keys sits at the project root in this test (no --at), so the
	// screen answers at /chaves and needs no session.
	mustWrite(t, filepath.Join(proj, "chaves_revogar_test.go"), chavesRevogarTest)

	// The whole point: no edit between adding and the gate being green.
	if out := run(t, proj, cli, "check"); !strings.Contains(out, "test") {
		t.Fatal(out)
	}
	// Named here so that deleting it is a failure and not a quieter test run.
	testOut := run(t, proj, "go", "test", ".", "-run", "TestChavesRevogarPeloFormularioDaTela", "-v")
	if !strings.Contains(testOut, "PASS: TestChavesRevogarPeloFormularioDaTela") {
		t.Fatalf("TestChavesRevogarPeloFormularioDaTela did not run:\n%s", testOut)
	}
	// #268: the server half of the outbox — the resend carries the same key,
	// one collection is recorded and the second answer is the first one.
	outbox := run(t, proj, "go", "test", ".", "-run", "TestColetaReenviadaNaoDuplica", "-v")
	if !strings.Contains(outbox, "PASS: TestColetaReenviadaNaoDuplica") {
		t.Fatalf("TestColetaReenviadaNaoDuplica did not run:\n%s", outbox)
	}
	// And the routes the worker is allowed to keep are the declared ones.
	rotas := run(t, proj, cli, "gen", "--check")
	if strings.Contains(rotas, "desatualizado") || strings.Contains(rotas, "out of date") {
		t.Fatalf("trilha gen is not up to date after the recipes:\n%s", rotas)
	}

	// A second run adds nothing and duplicates nothing.
	again := run(t, proj, cli, "add", "audit")
	if strings.Contains(again, "  + ") {
		t.Fatalf("running it again wrote a file:\n%s", again)
	}
	setup, err := os.ReadFile(filepath.Join(proj, "app", "setup.go"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(setup), "trilha:add audit"); n != 1 {
		t.Fatalf("the marker appears %d times:\n%s", n, setup)
	}
	// And the gate is still green after the second run.
	run(t, proj, cli, "check")
}

// TestAddStoreE2E is the SQL store, end to end. It is a project of its own and
// not one more name in the loop above, because this recipe changes what the
// app needs to boot: `store.Setup` refuses without DATABASE_URL, on purpose,
// and every other recipe's test builds an app.
//
// What it proves is what the recipe is for — the generated project vets, and
// the tests the recipe writes pass. Those tests are the interesting part: they
// run against a fake database/sql/driver, so they assert on the statement that
// left rather than on the code that wrote it.
func TestAddStoreE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en")
	cli := buildCLI(t, repo, tmp)

	proj := filepath.Join(tmp, "acervo")
	run(t, tmp, cli, "new", proj, "--module", "example.com/acervo", "--trilha-dir", repo)
	out := run(t, proj, cli, "add", "store")
	for _, f := range []string{
		"internal/store/store.go", "internal/store/dialeto.go", "internal/store/consulta.go",
		"internal/store/migrar.go", "migrations/migrations.go", "migrations/0001_init.sql",
	} {
		if !strings.Contains(out, f) {
			t.Errorf("add store did not write %s:\n%s", f, out)
		}
		if _, err := os.Stat(filepath.Join(proj, filepath.FromSlash(f))); err != nil {
			t.Errorf("%s is not there", f)
		}
	}
	// The driver is the project's to pick, and the recipe says so instead of
	// choosing one — that is what keeps the framework free of dependencies.
	if !strings.Contains(out, "go get modernc.org/sqlite") {
		t.Errorf("the next step does not say how to pick a driver:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(proj, "internal", "store", "driver.go")); err == nil {
		t.Error("the recipe chose a driver for the project")
	}

	// The gate, which runs the tests the recipe wrote.
	if out := run(t, proj, cli, "check"); !strings.Contains(out, "test") {
		t.Fatal(out)
	}
	// And they are the ones that matter: named here so that deleting one is a
	// failure and not a quieter test run.
	testOut := run(t, proj, "go", "test", "./internal/store/", "-v")
	for _, nome := range []string{
		"TestOrderByNaoDeixaAURLEscreverSQL",
		"TestPaginateLimitaOQueVemDeFora",
		"TestErroNaoCarregaOSegredoDoDSN",
		"TestMigrateRecusaArquivoQueMudouDepoisDeAplicado",
		"TestMigrateNuncaConcatenaValor",
	} {
		if !strings.Contains(testOut, "PASS: "+nome) {
			t.Errorf("%s did not run:\n%s", nome, testOut)
		}
	}

	// A second run writes nothing and does not duplicate the setup line.
	again := run(t, proj, cli, "add", "store")
	if strings.Contains(again, "  + ") {
		t.Fatalf("running it again wrote a file:\n%s", again)
	}
	setup, err := os.ReadFile(filepath.Join(proj, "app", "setup.go"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(setup), "trilha:add store"); n != 1 {
		t.Fatalf("the marker appears %d times:\n%s", n, setup)
	}
}

// TestGenerateCrudE2E is issue #115 end to end: from a struct to the screens,
// with nobody editing anything in between. It is the only place that proves
// the five generated files agree with each other — the store the pages use,
// the form the store accepts, and the test that walks all three.
func TestGenerateCrudE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en")
	t.Setenv("TRILHA_SECRET", "um-segredo-de-teste-com-mais-de-32-bytes")
	cli := buildCLI(t, repo, tmp)

	proj := filepath.Join(tmp, "loja")
	run(t, tmp, cli, "new", proj, "--module", "example.com/loja", "--trilha-dir", repo)

	// The struct the project already has, which is the whole premise: a CRUD
	// is generated for something that exists.
	dir := filepath.Join(proj, "internal", "docs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	tipo, err := os.ReadFile(filepath.Join(repo, "testdata", "crud", "tipo.go.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tipo.go"), tipo, 0o644); err != nil {
		t.Fatal(err)
	}

	out := run(t, proj, cli, "generate", "crud", "docs.Tipo", "--at", "app/admin/tipos")
	for _, quero := range []string{
		"internal/docs/tipo_store.go", "app/admin/tipos/page.go",
		"app/admin/tipos/new/page.go", "app/admin/tipos/id_/page.go",
		"tipo_crud_test.go", "app/setup.go", "/admin/tipos",
	} {
		if !strings.Contains(out, quero) {
			t.Fatalf("generate crud did not report %s:\n%s", quero, out)
		}
	}

	// The whole point: no edit between generating and the gate being green.
	// The generated test is inside it, so a CRUD whose screens disagree fails
	// here rather than on somebody's first afternoon with it.
	if out := run(t, proj, cli, "check"); !strings.Contains(out, "test") {
		t.Fatal(out)
	}

	// Generating again writes nothing — there is no --force, because a CRUD is
	// what somebody generates after editing one — and it says what running it
	// again is worth: with the struct unchanged, that the screens have
	// everything.
	out2 := run(t, proj, cli, "generate", "crud", "docs.Tipo", "--at", "app/admin/tipos")
	if !strings.Contains(out2, "already generated") || !strings.Contains(out2, "every field") {
		t.Fatal("the second run does not say what it found:\n" + out2)
	}

	// And with a field the screens do not have — which is the reason somebody
	// runs it a second time — it says which, and where it goes.
	caminhoTipo := filepath.Join(proj, "internal", "docs", "tipo.go")
	src, err := os.ReadFile(caminhoTipo)
	if err != nil {
		t.Fatal(err)
	}
	tag := "`" + `json:"descricao" form:"descricao" validate:"max=200"` + "`"
	grown := strings.Replace(string(src), "type Tipo struct {",
		"type Tipo struct {\n\tDescricao string "+tag, 1)
	mustWrite(t, caminhoTipo, grown)
	out3 := run(t, proj, cli, "generate", "crud", "docs.Tipo", "--at", "app/admin/tipos")
	for _, want := range []string{"Descricao", "ui.Field(\"descricao\"", "app/admin/tipos/new/page.go:"} {
		if !strings.Contains(out3, want) {
			t.Fatalf("the diff does not say %q:\n%s", want, out3)
		}
	}
	// Still nothing written: the file on disk is the one that was edited.
	after, err := os.ReadFile(filepath.Join(proj, "app", "admin", "tipos", "new", "page.go"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(after), "descricao") {
		t.Fatal("the second run wrote into the form")
	}
}

// TestGenerateCrudStoreE2E is the other half of #115: the CRUD written
// against the store recipe, in SQL.
//
// What it proves is the thing that cannot be proved by reading the templates:
// that the generated store compiles against the recipe's kit, that the
// migration it writes is applied by the recipe's runner, and that a project
// that has neither a driver nor a DATABASE_URL is still green — because the
// framework cannot run `go get` for anybody, and a skeleton that is red until
// you do is not a starting point.
func TestGenerateCrudStoreE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en")
	t.Setenv("TRILHA_SECRET", "um-segredo-de-teste-com-mais-de-32-bytes")
	cli := buildCLI(t, repo, tmp)

	proj := filepath.Join(tmp, "acervo")
	run(t, tmp, cli, "new", proj, "--module", "example.com/acervo", "--trilha-dir", repo)
	tipo, err := os.ReadFile(filepath.Join(repo, "testdata", "crud", "tipo.go.txt"))
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(proj, "internal", "docs", "tipo.go"), string(tipo))

	// Without the recipe there is nothing to write against, and the refusal is
	// the command that fixes it — before a single file is written.
	saida, err := runErr(t, proj, cli, "generate", "crud", "docs.Tipo", "--store", "sqlite")
	if err == nil || !strings.Contains(saida, "trilha add store") {
		t.Fatalf("--store without the recipe did not say what to run:\n%s", saida)
	}
	if _, err := os.Stat(filepath.Join(proj, "app", "tipos", "page.go")); err == nil {
		t.Fatal("the refusal left a screen on disk")
	}

	run(t, proj, cli, "add", "store")
	out := run(t, proj, cli, "generate", "crud", "docs.Tipo", "--at", "app/admin/tipos", "--store", "sqlite")
	for _, quero := range []string{
		"internal/docs/tipo_store_sql.go", "internal/docs/tipo_store_sql_test.go",
		"migrations/0002_tipos.sql", "app/setup.go",
	} {
		if !strings.Contains(out, quero) {
			t.Fatalf("generate crud --store did not report %s:\n%s", quero, out)
		}
	}

	// The migration is numbered after the recipe's own, because name order is
	// apply order: a file numbered behind one that already ran never runs.
	mig, err := os.ReadFile(filepath.Join(proj, "migrations", "0002_tipos.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mig), "CREATE TABLE IF NOT EXISTS tipos") {
		t.Fatalf("the migration does not create the table:\n%s", mig)
	}

	// The pool exists only after the recipe's Setup ran, so the line that
	// reads it comes after — a Provide above it would hand the screens a nil
	// database, and that failure waits for the first request.
	setup, err := os.ReadFile(filepath.Join(proj, "app", "setup.go"))
	if err != nil {
		t.Fatal(err)
	}
	texto := string(setup)
	if i, j := strings.Index(texto, "store.Setup(a)"), strings.Index(texto, "NewTipoSQL"); i < 0 || j < i {
		t.Fatalf("the SQL store is not provided after store.Setup:\n%s", texto)
	}

	// Green with no driver installed and no DATABASE_URL: the generated CRUD
	// test skips with a sentence that says why, and the store's own test —
	// the one that reads the statements — runs anyway.
	if out := run(t, proj, cli, "check"); !strings.Contains(out, "ok") {
		t.Fatal(out)
	}
	if _, err := os.Stat(filepath.Join(proj, "internal", "store", "driver.go")); err == nil {
		t.Fatal("the generator picked a driver, which is the project's choice")
	}
	// And the statements the store builds are asserted in the project itself,
	// without a database — run here by name so a template that stopped
	// producing them fails this test and not somebody's afternoon.
	prova := run(t, proj, "go", "test", "./internal/docs/", "-run", "TestTipoSQL", "-v")
	for _, quero := range []string{
		"TestTipoSQLOrderingComesFromTheTable", "TestTipoSQLPageHasACeiling",
		"TestTipoSQLSearchTravelsAsAnArgument",
	} {
		if !strings.Contains(prova, "PASS: "+quero) {
			t.Fatalf("%s did not run:\n%s", quero, prova)
		}
	}
}

func TestGenerateCrudOptionsE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en")
	t.Setenv("TRILHA_SECRET", "um-segredo-de-teste-com-mais-de-32-bytes")
	cli := buildCLI(t, repo, tmp)

	proj := filepath.Join(tmp, "gestao")
	run(t, tmp, cli, "new", proj, "--module", "example.com/gestao", "--template", "app", "--trilha-dir", repo, "--no-tidy")
	tipo, err := os.ReadFile(filepath.Join(repo, "testdata", "crud", "tipo.go.txt"))
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(proj, "internal", "docs", "tipo.go"), string(tipo))
	run(t, proj, cli, "generate", "crud", "docs.Tipo", "--at", "app/admin/tipos", "--tenant", "--policy", "docs", "--schema")

	for _, args := range [][]string{{cli, "gen", "--check"}, {"go", "vet", "./..."}, {"go", "test", "./..."}} {
		run(t, proj, args[0], args[1:]...)
	}
	form, err := os.ReadFile(filepath.Join(proj, "app", "admin", "tipos", "new", "page.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(form), "ui.SchemaForm") {
		t.Fatalf("--schema did not use ui.SchemaForm:\n%s", form)
	}
	middleware, err := os.ReadFile(filepath.Join(proj, "app", "admin", "tipos", "middleware.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"RequireTenant", `RequirePolicy(acesso.Policy, "docs", "administrar")`} {
		if !strings.Contains(string(middleware), want) {
			t.Fatalf("generated middleware misses %q:\n%s", want, middleware)
		}
	}
}

// TestTemplateAppE2E is issue #65 end to end: `trilha new --template app` has
// to produce a project that is already green — it compiles, `trilha check`
// passes and the tests that come with it pass — without a single edit. A
// skeleton that needs a fix before it runs is not a starting point.
func TestTemplateAppE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en")
	cli := buildCLI(t, repo, tmp)

	proj := filepath.Join(tmp, "gestao")
	run(t, tmp, cli, "new", proj, "--module", "example.com/gestao", "--template", "app", "--trilha-dir", repo)
	for _, f := range []string{
		"app/page.go", "app/middleware.go", "app/entrar/page.go", "app/sair/route.go",
		"app/items/page.go", "app/items/new/page.go", "app/items/id_/page.go",
		"internal/store/store.go", "internal/sessao/sessao.go", "app_test.go",
		"go.mod", "trilha_gen.go", "public/ui.css",
	} {
		if _, err := os.Stat(filepath.Join(proj, f)); err != nil {
			t.Fatalf("missing %s", f)
		}
	}
	// The middleware at the root of app/ is what protects the tree, so every
	// route below it shows up in the listing of routes.
	out := run(t, proj, cli, "routes")
	for _, want := range []string{"/entrar", "/items", "/items/new", "/items/{id}"} {
		if !strings.Contains(out, want) {
			t.Fatalf("route %s missing from:\n%s", want, out)
		}
	}
	// check is gen + gofmt + vet + test + audit: the whole bar the project is
	// held to from its first day.
	t.Setenv("TRILHA_SECRET", "an-e2e-secret-with-more-than-32-bytes!!")
	if out := run(t, proj, cli, "check"); !strings.Contains(out, "ok") {
		t.Fatal(out)
	}

	// #143: the CRUD generated inside this template lands under a folder the
	// root middleware closes. What it used to write was a test that answered
	// 401 and read as "the generator is broken"; what it writes now opens a
	// session first, with the helper the template ships.
	tipoSrc := "package docs\n\nimport \"time\"\n\ntype Tipo struct {\n" +
		"\tID       string    " + "`" + `json:"id"` + "`" + "\n" +
		"\tNome     string    " + "`" + `json:"nome" validate:"required,max=80" label:"Nome"` + "`" + "\n" +
		"\tCriadoEm time.Time " + "`" + `json:"criado_em"` + "`" + "\n}\n"
	mustWrite(t, filepath.Join(proj, "internal", "docs", "tipo.go"), tipoSrc)
	saida := run(t, proj, cli, "generate", "crud", "docs.Tipo", "--at", "app/admin/tipos")
	if !strings.Contains(saida, "sessaotest") {
		t.Fatalf("the generator did not notice the guarded folder:\n%s", saida)
	}
	if out := run(t, proj, cli, "check"); !strings.Contains(out, "ok") {
		t.Fatal(out)
	}
	// #144: the login of this template is the recipe, so the screens that need
	// a session can be added to a project made with it — which is the whole
	// reason the template stopped having a login of its own.
	run(t, proj, cli, "add", "users")
	if out := run(t, proj, cli, "check"); !strings.Contains(out, "ok") {
		t.Fatal(out)
	}
	// And there is one session package, not two.
	if _, err := os.Stat(filepath.Join(proj, "internal", "session")); err == nil {
		t.Fatal("the template still ships a login of its own")
	}

	// --with "" is a choice and not an absence: somebody who typed it asked
	// for the skeleton. But the app template's app/layout.go and
	// app/middleware.go import internal/sessao, which only login writes — #212
	// — so login comes along anyway, with a warning, and the skeleton still
	// compiles.
	pelado := filepath.Join(tmp, "pelado")
	out = run(t, tmp, cli, "new", pelado, "--module", "example.com/pelado", "--template", "app",
		"--with", "", "--trilha-dir", repo, "--no-tidy")
	if !strings.Contains(out, "login") {
		t.Fatalf("no warning that login was added for the template:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(pelado, "app", "admin", "auditoria")); err == nil {
		t.Fatal(`--with "" still wrote the administration screens`)
	}
	if _, err := os.Stat(filepath.Join(pelado, "internal", "sessao")); err != nil {
		t.Fatal(`--with "" did not bring the login the template depends on`)
	}
	if out, err := runErr(t, pelado, "go", "vet", "./..."); err != nil {
		t.Fatalf("go vet failed on a project made with --with \"\":\n%s", out)
	}

	// Any --with on the app template that drops login gets it back the same
	// way — the template's dependency, not just the flag's absence.
	semLogin := filepath.Join(tmp, "sem-login")
	run(t, tmp, cli, "new", semLogin, "--module", "example.com/semlogin", "--template", "app",
		"--with", "audit", "--trilha-dir", repo, "--no-tidy")
	if out, err := runErr(t, semLogin, "go", "vet", "./..."); err != nil {
		t.Fatalf("go vet failed on --with audit (no login):\n%s", out)
	}

	// An unknown recipe name refuses before anything is written, and says
	// which names are valid — silently accepting a typo is worse than the
	// error, because it looks like it worked.
	bogus := filepath.Join(tmp, "bogus")
	if out, err := runErr(t, tmp, cli, "new", bogus, "--with", "bogus", "--no-tidy"); err == nil {
		t.Fatalf("--with bogus was accepted silently:\n%s", out)
	} else if !strings.Contains(out, "bogus") || !strings.Contains(out, "api-keys") {
		t.Fatalf("the refusal does not name the unknown recipe and the valid ones:\n%s", out)
	}
	if _, err := os.Stat(bogus); err == nil {
		t.Fatal("--with bogus wrote a project before refusing")
	}

	// And the recipes are not the app template's alone.
	blog := filepath.Join(tmp, "blogue")
	run(t, tmp, cli, "new", blog, "--module", "example.com/blogue",
		"--with", "audit", "--trilha-dir", repo, "--no-tidy")
	if _, err := os.Stat(filepath.Join(blog, "app", "auditoria", "page.go")); err != nil {
		t.Fatal("--with audit did nothing on the blog template:", err)
	}

	// An unknown shape is a message, not a stack trace.
	cmd := exec.Command(cli, "new", filepath.Join(tmp, "nope"), "--template", "banana", "--no-tidy")
	cmd.Dir = tmp
	if b, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(b), "--template") {
		t.Fatalf("expected a complaint about --template, got %v\n%s", err, b)
	}
}

// TestMigrateNextE2E is issue #59 end to end: the skeleton the migration writes
// has to compile in a real project, not only match a golden. What it proves is
// that a team can run the command on day one, run `trilha gen`, and still have
// something that builds — the port then happens screen by screen, on green.
func TestMigrateNextE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en")
	cli := buildCLI(t, repo, tmp)

	proj := filepath.Join(tmp, "portado")
	run(t, tmp, cli, "new", proj, "--module", "example.com/portado", "--trilha-dir", repo)

	next := filepath.Join(repo, "testdata", "next")
	out := run(t, proj, cli, "migrate", "next", next, "--dry-run")
	if !strings.Contains(out, "would be written") {
		t.Fatal(out)
	}
	if _, err := os.Stat(filepath.Join(proj, "MIGRATION.md")); err == nil {
		t.Fatal("--dry-run must write nothing")
	}
	out = run(t, proj, cli, "migrate", "next", next)
	// The page trilha new wrote is kept: the migration adds, it does not take over.
	if !regexp.MustCompile(`app/page\.go\s+kept`).MatchString(out) {
		t.Fatal(out)
	}
	if !strings.Contains(out, "no equivalent here") {
		t.Fatal(out)
	}
	report, err := os.ReadFile(filepath.Join(proj, "MIGRATION.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"| `app/documents/[id]/page.tsx`", "B — polling", "root layout", "trilha ui describe"} {
		if !strings.Contains(string(report), want) {
			t.Fatalf("MIGRATION.md missing %q:\n%s", want, report)
		}
	}
	// The routes are new, so the generated file is stale until `gen` runs.
	checkCmd := exec.Command(cli, "gen", "--check")
	checkCmd.Dir = proj
	if _, err := checkCmd.CombinedOutput(); err == nil {
		t.Fatal("gen --check must fail before gen")
	}
	run(t, proj, cli, "gen")
	run(t, proj, cli, "gen", "--check")
	run(t, proj, "go", "build", "./...")
	run(t, proj, "go", "vet", "./...")
	out = run(t, proj, cli, "routes")
	for _, want := range []string{"/documents/{id}", "/files/{path...}", "/api/documents"} {
		if !strings.Contains(out, want) {
			t.Fatalf("routes missing %s:\n%s", want, out)
		}
	}

	// The other half of the same migration (issue #59 writes the screens, #61
	// writes the types they read): the client of the API that stayed where it
	// was has to compile inside the project that just appeared.
	doc := filepath.Join(repo, "testdata", "openapi", "acervo.json")
	out = run(t, proj, cli, "client", doc)
	if !strings.Contains(out, "internal/api/client.go") || !strings.Contains(out, "oneOf/anyOf") {
		t.Fatal(out)
	}
	gen := filepath.Join(proj, "internal", "api", "client.go")
	if b, _ := os.ReadFile(gen); !strings.Contains(string(b), "func (g *Documents) ListDocuments(") {
		t.Fatalf("client.go = %.400s", b)
	}
	run(t, proj, "go", "build", "./...")
	if out := run(t, proj, cli, "client", doc, "--check"); !strings.Contains(out, "up to date") {
		t.Fatal(out)
	}
	// The document moved and nobody regenerated: that is what --check is for.
	b, _ := os.ReadFile(gen)
	os.WriteFile(gen, append(b, []byte("\n// touched\n")...), 0o644)
	stale := exec.Command(cli, "client", doc, "--check")
	stale.Dir = proj
	if out, err := stale.CombinedOutput(); err == nil || !strings.Contains(string(out), "out of date") {
		t.Fatal(string(out), err)
	}

	// Spec 122 (#157): an API written without response_model declares no schema
	// for the answer, so every method gives back json.RawMessage. The file
	// compiles and types nothing, and the count is the only thing that says so
	// before somebody opens it.
	semSchema := filepath.Join(tmp, "sem-schema.json")
	os.WriteFile(semSchema, []byte(`{"openapi":"3.1.0","info":{"title":"x","version":"1"},"paths":{
		"/api/folhas":{"get":{"operationId":"listar","tags":["folhas"],"responses":{"200":{"description":"ok",
			"content":{"application/json":{"schema":{}}}}}}},
		"/api/saude":{"get":{"operationId":"saude","tags":["sistema"],"responses":{"200":{"description":"ok",
			"content":{"application/json":{"schema":{"type":"object","properties":{"ok":{"type":"boolean"}}}}}}}}}}}`), 0o644)
	out = run(t, proj, cli, "client", semSchema, "--out", "internal/sem", "--verbose")
	for _, want := range []string{"1/2 operations have no response schema", "response_model", "GET /api/folhas"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the report says nothing about the untyped operation (%q):\n%s", want, out)
		}
	}
	// --fail-on-untyped is the same run with an exit code, for the CI of
	// whoever is migrating: the file is still written.
	fail := exec.Command(cli, "client", semSchema, "--out", "internal/sem", "--fail-on-untyped")
	fail.Dir = proj
	if out, err := fail.CombinedOutput(); err == nil || !strings.Contains(string(out), "--fail-on-untyped") {
		t.Fatalf("--fail-on-untyped did not fail: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(proj, "internal", "sem", "client.go")); err != nil {
		t.Fatal("--fail-on-untyped must still write the client")
	}
	run(t, proj, "go", "build", "./...")
	// And a document that types every answer says nothing at all.
	if out := run(t, proj, cli, "client", doc, "--out", "internal/tipado"); strings.Contains(out, "no response schema") {
		t.Fatalf("a document with schemas got the warning anyway:\n%s", out)
	}
}

// Issue #70: the types of the islands come out of the same command that keeps
// trilha_gen.go honest, so nobody has to remember a second one.
func TestIslandTypesE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en")
	cli := buildCLI(t, repo, tmp)

	proj := filepath.Join(tmp, "ilhas")
	run(t, tmp, cli, "new", proj, "--module", "example.com/ilhas", "--trilha-dir", repo)
	dts := filepath.Join(proj, "public", "islands.d.ts")

	// An app with no island gets no declaration file.
	run(t, proj, cli, "gen")
	if _, err := os.Stat(dts); err == nil {
		t.Fatal("an app without islands should not get islands.d.ts")
	}

	page := filepath.Join(proj, "app", "page.go")
	src := `package app

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
)

// CounterProps is what the counter starts from.
type CounterProps struct {
	Start int      ` + "`json:\"start\"`" + `
	Tags  []string ` + "`json:\"tags,omitempty\"`" + `
}

func Page(c *trilha.Ctx) (h.Node, error) {
	return h.Div(c.Island("/counter.js", CounterProps{Start: 1})), nil
}
`
	if err := os.WriteFile(page, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := run(t, proj, cli, "gen")
	if !strings.Contains(out, "islands.d.ts") {
		t.Fatal(out)
	}
	got, err := os.ReadFile(dts)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"/counter.js": CounterProps;`,
		"start: number;",
		"tags?: string[];",
		"export interface TrilhaIsland<A extends string = string> {",
	} {
		if !strings.Contains(string(got), want) {
			t.Fatalf("islands.d.ts missing %q:\n%s", want, got)
		}
	}
	run(t, proj, cli, "gen", "--check")

	// A prop that changed and a file nobody regenerated: --check is the line in
	// the CI that says so.
	if err := os.WriteFile(dts, append(got, []byte("// stale\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	stale := exec.Command(cli, "gen", "--check")
	stale.Dir = proj
	if out, err := stale.CombinedOutput(); err == nil {
		t.Fatalf("gen --check accepted a stale islands.d.ts:\n%s", out)
	}

	// The last island gone takes the generated file with it.
	run(t, proj, cli, "gen")
	if err := os.WriteFile(page, []byte(strings.Replace(src,
		`c.Island("/counter.js", CounterProps{Start: 1})`, `h.Text("nada")`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, proj, cli, "gen")
	if _, err := os.Stat(dts); err == nil {
		t.Fatal("the declaration outlived the last island")
	}
}

// Issue #70: a JavaScript module an island needs comes down once, lands in the
// repository and is pinned. There is no resolver, no manifest and no install
// step — the file is the dependency, and vendor.lock is the proof.
func TestVendorE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	const module = "export const h = () => {};\n"
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/preact@10.19.3" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/javascript")
		io.WriteString(w, module)
	}))
	defer cdn.Close()

	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en")
	cli := buildCLI(t, repo, tmp)
	proj := filepath.Join(tmp, "ilhas")
	run(t, tmp, cli, "new", proj, "--module", "example.com/ilhas", "--trilha-dir", repo)

	out := run(t, proj, cli, "vendor", "preact@10.19.3", "--from", cdn.URL)
	if !strings.Contains(out, "public/vendor/preact.js") {
		t.Fatal(out)
	}
	got, err := os.ReadFile(filepath.Join(proj, "public", "vendor", "preact.js"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != module {
		t.Fatalf("what came down is not what was served: %q", got)
	}
	lock, err := os.ReadFile(filepath.Join(proj, "vendor.lock"))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(module))
	for _, want := range []string{"preact 10.19.3", hex.EncodeToString(sum[:]), "public/vendor/preact.js", cdn.URL} {
		if !strings.Contains(string(lock), want) {
			t.Fatalf("vendor.lock missing %q:\n%s", want, lock)
		}
	}
	run(t, proj, cli, "vendor", "--check")
	if out := run(t, proj, cli, "vendor"); !strings.Contains(out, "preact") {
		t.Fatal(out)
	}

	// A file that changed under a version that did not is exactly what the lock
	// is for.
	if err := os.WriteFile(filepath.Join(proj, "public", "vendor", "preact.js"),
		[]byte(module+"// and something else\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := exec.Command(cli, "vendor", "--check")
	bad.Dir = proj
	outb, err := bad.CombinedOutput()
	if err == nil || !strings.Contains(string(outb), "changed since it was pinned") {
		t.Fatalf("--check accepted a changed module: %v\n%s", err, outb)
	}

	// And a module somebody dropped in by hand is not vendored, it is just there.
	run(t, proj, cli, "vendor", "preact@10.19.3", "--from", cdn.URL)
	if err := os.WriteFile(filepath.Join(proj, "public", "vendor", "htm.js"), []byte("//\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loose := exec.Command(cli, "vendor", "--check")
	loose.Dir = proj
	outl, err := loose.CombinedOutput()
	if err == nil || !strings.Contains(string(outl), "not in vendor.lock") {
		t.Fatalf("--check accepted an unpinned module: %v\n%s", err, outl)
	}
}

// Spec 061 (#50): the MCP server is a wrapper, and this is what proves it —
// the tool answers byte for byte what the command answers. It also checks the
// part that is a security property and not a feature: without --write, the
// tool that writes is not in tools/list at all.
func TestMCPServerE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en")
	cli := buildCLI(t, repo, tmp)

	proj := filepath.Join(tmp, "servido")
	run(t, tmp, cli, "new", proj, "--module", "example.com/servido", "--trilha-dir", repo)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	dial := func(args ...string) *mcp.Client {
		t.Helper()
		c, err := mcp.Dial(ctx, func(context.Context) (mcp.Transport, error) {
			cmd := exec.CommandContext(ctx, cli, args...)
			cmd.Dir = proj // the project is decided here, not by any argument
			cmd.Stderr = io.Discard
			in, err := cmd.StdinPipe()
			if err != nil {
				return nil, err
			}
			out, err := cmd.StdoutPipe()
			if err != nil {
				return nil, err
			}
			if err := cmd.Start(); err != nil {
				return nil, err
			}
			return mcp.Pipe(out, in, func() error {
				_ = in.Close()
				_ = cmd.Process.Kill()
				_ = cmd.Wait()
				return nil
			}), nil
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		return c
	}

	names := func(c *mcp.Client) []string {
		t.Helper()
		list, err := c.ListTools(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, i := range list {
			out = append(out, i.Name)
		}
		sort.Strings(out)
		return out
	}

	// Read-only by default: generate is not offered, so it cannot be called.
	ro := dial("mcp")
	got := names(ro)
	if strings.Join(got, ",") != "check,describe_project,get_context,get_page,get_pattern,routes,search_code,search_docs,ui_describe" {
		t.Fatalf("tools without --write = %v", got)
	}
	// The context tools answer from the project (spec 165): the map an agent
	// reads before it opens a file.
	if res, err := ro.CallTool(ctx, "get_context", json.RawMessage(`{}`)); err != nil || !strings.Contains(res.Text(), "/") {
		t.Fatalf("get_context: %v %v", err, res)
	}
	if !refused(t, ctx, ro, "generate", `{"kind":"page","target":"/x"}`) {
		t.Fatal("a tool that was never offered answered anyway")
	}

	// The proof that it is a wrapper: the same bytes as the command.
	res, err := ro.CallTool(ctx, "routes", json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if direct := run(t, proj, cli, "routes"); res.Text() != direct {
		t.Fatalf("the tool and the command disagree:\ntool: %q\ncmd:  %q", res.Text(), direct)
	}

	// The catalogue answers without a project and without a process.
	if res, err := ro.CallTool(ctx, "ui_describe", json.RawMessage(`{"component":"Field"}`)); err != nil {
		t.Fatal(err)
	} else if !strings.Contains(res.Text(), "Field") {
		t.Fatalf("ui_describe = %q", res.Text())
	}
	if !refused(t, ctx, ro, "ui_describe", `{"component":"../../etc/passwd"}`) {
		t.Fatal("a name that is a path was accepted")
	}

	// The documentation of this version (spec 195): the page the tool
	// answers is, byte for byte, the page `trilha docs` prints.
	if res, err := ro.CallTool(ctx, "get_page", json.RawMessage(`{"path":"/reference/mcp"}`)); err != nil || res.IsError {
		t.Fatalf("get_page: %v %v", err, res)
	} else if direct := run(t, proj, cli, "docs", "/reference/mcp"); res.Text() != direct || !strings.HasPrefix(direct, "# mcp\n") {
		t.Fatalf("get_page and trilha docs disagree:\ntool: %.200q\ncmd:  %.200q", res.Text(), direct)
	}

	// MCP 2026-07-28 (spec 194): a client that opens without initialize
	// discovers and calls on the same binary, one request per line.
	modern := exec.CommandContext(ctx, cli, "mcp")
	modern.Dir = proj
	modern.Stderr = io.Discard
	meta := `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}`
	modern.Stdin = strings.NewReader(`{"jsonrpc":"2.0","id":"d","method":"server/discover","params":{` + meta + `}}` + "\n" +
		`{"jsonrpc":"2.0","id":"c","method":"tools/call","params":{` + meta + `,"name":"routes"}}` + "\n")
	mout, err := modern.Output()
	if err != nil {
		t.Fatalf("trilha mcp, 2026-07-28: %v", err)
	}
	replies := strings.Split(strings.TrimSpace(string(mout)), "\n")
	if len(replies) != 2 || !strings.Contains(replies[0], `"supportedVersions":["2026-07-28","2025-11-25","2025-06-18","2025-03-26"]`) ||
		!strings.Contains(replies[1], `"resultType":"complete"`) || !strings.Contains(replies[1], `"isError":false`) {
		t.Fatalf("trilha mcp, 2026-07-28:\n%s", mout)
	}

	// With --write the tool appears, and writing is all it does differently.
	rw := dial("mcp", "--write")
	if got := names(rw); strings.Join(got, ",") != "check,describe_project,generate,get_context,get_page,get_pattern,routes,search_code,search_docs,ui_describe" {
		t.Fatalf("tools with --write = %v", got)
	}
	if _, err := rw.CallTool(ctx, "generate", json.RawMessage(`{"kind":"page","target":"/relatorio"}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(proj, "app", "relatorio", "page.go")); err != nil {
		t.Fatalf("generate did not write the page: %v", err)
	}
	// And a refusal stays a refusal even when the tool is offered.
	if !refused(t, ctx, rw, "generate", `{"kind":"page","target":"/../../etc/x"}`) {
		t.Fatal("a path that climbs out of the project was accepted")
	}

	devMCPE2E(t, ctx, cli, proj)
}

// devMCPE2E starts a real `trilha dev` on the project and asks its MCP
// endpoint (spec 195) what an agent asks: the routes, the errors, the log.
// It stops dev with an interrupt so the app it started stops too, which
// Windows cannot send to a process, so the part is skipped there.
func devMCPE2E(t *testing.T, ctx context.Context, cli, proj string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Log("trilha dev MCP: skipped on Windows (no interrupt to stop dev and its app)")
		return
	}
	cmd := exec.CommandContext(ctx, cli, "dev", "--addr", "127.0.0.1:0")
	cmd.Dir = proj
	cmd.Stderr = io.Discard
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Signal(os.Interrupt)
		_ = cmd.Wait()
	}()
	lines := make(chan string, 64)
	go func() {
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	var mcpURL string
	var printed []string
	for ready := false; !ready; {
		select {
		case l, ok := <-lines:
			if !ok {
				t.Fatalf("trilha dev ended:\n%s", strings.Join(printed, "\n"))
			}
			printed = append(printed, l)
			if f := strings.Fields(l); len(f) >= 2 && f[0] == "mcp:" {
				mcpURL = f[1]
			}
			ready = strings.HasPrefix(l, "✓")
			if strings.HasPrefix(l, "✗") {
				t.Fatalf("trilha dev did not build:\n%s", strings.Join(printed, "\n"))
			}
		case <-time.After(2 * time.Minute):
			t.Fatalf("trilha dev not ready:\n%s", strings.Join(printed, "\n"))
		}
	}
	go func() {
		for range lines {
		}
	}()
	if !strings.HasSuffix(mcpURL, "/_trilha/mcp") {
		t.Fatalf("trilha dev did not print its MCP address:\n%s", strings.Join(printed, "\n"))
	}
	t.Logf("trilha dev MCP at %s", mcpURL)
	call := func(tool, args string) string {
		t.Helper()
		body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}},"name":"` + tool + `","arguments":` + args + `}}`
		req, err := http.NewRequest(http.MethodPost, mcpURL, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("MCP-Protocol-Version", "2026-07-28")
		req.Header.Set("Mcp-Method", "tools/call")
		req.Header.Set("Mcp-Name", tool)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		var r struct {
			Result struct {
				Content []struct{ Text string }
				IsError bool
			}
		}
		if resp.StatusCode != 200 || json.Unmarshal(b, &r) != nil || r.Result.IsError || len(r.Result.Content) == 0 {
			t.Fatalf("%s: %d %s", tool, resp.StatusCode, b)
		}
		return r.Result.Content[0].Text
	}
	if out := call("list_routes", `{"path":"/relatorio"}`); !strings.Contains(out, `"app/relatorio/page.go"`) || !strings.Contains(out, `"pattern": "/relatorio"`) {
		t.Fatalf("list_routes:\n%s", out)
	}
	if out := call("get_errors", `{}`); !strings.Contains(out, `"build": ""`) {
		t.Fatalf("get_errors on a running app:\n%s", out)
	}
	if out := call("get_logs", `{"limit":20}`); !strings.Contains(out, "✓") {
		t.Fatalf("get_logs:\n%s", out)
	}
	if out := call("get_page", `{"path":"mcp"}`); !strings.HasPrefix(out, "# mcp") {
		t.Fatalf("get_page on dev:\n%.200s", out)
	}
}

// refused says whether the server turned the call down. A tool error travels
// inside the result (isError), not as a transport error: that is the MCP
// contract, and a test that checks the Go error instead would pass while the
// server happily answered.
func refused(t *testing.T, ctx context.Context, c *mcp.Client, tool, args string) bool {
	t.Helper()
	res, err := c.CallTool(ctx, tool, json.RawMessage(args))
	if err != nil {
		return true
	}
	return res.IsError
}

// #253, #254 — several recipes in one call, the language flag wherever it
// stands, and a name nobody answers to refuses the whole call before a file
// is written.
func TestAddSeveralRecipesE2E(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	repo, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := t.TempDir()
	t.Setenv("TRILHA_LANG", "en")
	t.Setenv("TRILHA_SECRET", "um-segredo-de-teste-com-mais-de-32-bytes")
	cli := buildCLI(t, repo, tmp)

	proj := filepath.Join(tmp, "loja")
	run(t, tmp, cli, "new", proj, "--module", "example.com/loja", "--trilha-dir", repo)

	if out, err := runErr(t, proj, cli, "add", "login", "typo"); err == nil {
		t.Fatalf("add login typo wrote:\n%s", out)
	} else if !strings.Contains(out, "typo") {
		t.Fatalf("the refusal does not name the typo:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(proj, "app", "entrar")); err == nil {
		t.Fatal("add login typo wrote login before refusing typo")
	}

	out := run(t, proj, cli, "add", "login", "users", "audit", "--lang", "pt")
	for _, want := range []string{"login:", "users:", "audit:", "app/entrar/page.go", "app/usuarios/"} {
		if !strings.Contains(out, want) {
			t.Fatalf("add login users audit --lang pt did not print %q:\n%s", want, out)
		}
	}
	page, err := os.ReadFile(filepath.Join(proj, "app", "entrar", "page.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), "Entrar") {
		t.Fatalf("--lang pt after the names was not read:\n%s", page)
	}
	for _, dir := range []string{"usuarios", "auditoria"} {
		if _, err := os.Stat(filepath.Join(proj, "app", dir)); err != nil {
			t.Fatalf("app/%s missing after add login users audit: %v", dir, err)
		}
	}
	run(t, proj, cli, "check")
}
