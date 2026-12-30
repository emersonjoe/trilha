package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/emersonjoe/trilha/internal/checkerr"
	"github.com/emersonjoe/trilha/internal/islands"
)

// fakeVulncheck puts a govulncheck in the PATH that answers what the test
// asks. The outputs and the exit codes below are the ones of the real tool.
func fakeVulncheck(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join(dir, "v.go")
	if err := os.WriteFile(src, []byte(`package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	fmt.Println(os.Getenv("FAKE_OUT"))
	n, _ := strconv.Atoi(os.Getenv("FAKE_EXIT"))
	os.Exit(n)
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "govulncheck")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, src)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GO111MODULE=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fake govulncheck: %s", out)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// Whoever asked for the scan never gets a green check without one: a tool that
// is missing, offline or broken fails the gate, and says which.
func TestCheckVulnNeverPassesWithoutScanning(t *testing.T) {
	t.Setenv("TRILHA_LANG", "en")
	p := &project{Root: t.TempDir()}
	for _, off := range []string{"", "0", "false"} {
		t.Setenv("TRILHA_CHECK_VULN", off)
		if status, _ := checkStepVuln(p, false); status != statusSkipped {
			t.Errorf("TRILHA_CHECK_VULN=%q: %s", off, status)
		}
	}
	path := os.Getenv("PATH")
	t.Setenv("TRILHA_CHECK_VULN", "1")
	t.Setenv("PATH", t.TempDir())
	status, probs := checkStepVuln(p, false)
	if status != statusFailed || len(probs) != 1 || probs[0].Code != "E_VULN_SCAN" || !strings.Contains(probs[0].Fix, "go install") {
		t.Fatalf("not installed: %s %+v", status, probs)
	}
	if d, ok := checkerr.ByCode(probs[0].Code); !ok || !strings.Contains(d.Cause, "did not run") {
		t.Errorf("the catalog confuses it with an advisory: %+v", d)
	}
	t.Setenv("PATH", path)
	fakeVulncheck(t)

	const found = "=== Symbol Results ===\n\nVulnerability #1: GO-2021-0113\n  Module: golang.org/x/text\n    Found in: golang.org/x/text@v0.3.0\n"
	for _, c := range []struct{ name, exit, out, status, code string }{
		{"clean", "0", "No vulnerabilities found.", statusOK, ""},
		{"reached", "3", found, statusFailed, "E_VULN_GO-2021-0113"},
		{"reached, in words this version does not know", "3", "something new", statusFailed, "E_VULN_SCAN"},
		{"offline", "1", `govulncheck: fetching vulnerabilities: Get "https://vuln.go.dev/index/modules.json.gz": Forbidden`, statusFailed, "E_VULN_SCAN"},
		{"crashed", "2", "panic: unexpected expr: *ast.KeyValueExpr", statusFailed, "E_VULN_SCAN"},
	} {
		t.Setenv("FAKE_EXIT", c.exit)
		t.Setenv("FAKE_OUT", c.out)
		for _, on := range []string{"1", "true"} {
			t.Setenv("TRILHA_CHECK_VULN", on)
			status, probs := checkStepVuln(p, false)
			code := ""
			if len(probs) > 0 {
				code = probs[0].Code
			}
			if status != c.status || code != c.code {
				t.Errorf("%s (%s): %s %q, want %s %q", c.name, on, status, code, c.status, c.code)
			}
		}
	}
}

// The types of the islands are generated like the routes: the same gate holds
// them, and what writes one writes the other.
func TestCheckGenHoldsTheIslandTypes(t *testing.T) {
	const page = `package app

import (
	"github.com/emersonjoe/trilha"
	"github.com/emersonjoe/trilha/h"
)

func Page(c *trilha.Ctx) (h.Node, error) { return c.Island("/jogo.js", nil), nil }
`
	p := islandsProject(t, map[string]string{"app/page.go": page})
	p.Module = "example.com/jogo"
	if _, err := generate(p); err != nil {
		t.Fatal(err)
	}
	types := filepath.Join(p.Root, filepath.FromSlash(islands.FileName))
	if !strings.Contains(read(t, types), `"/jogo.js"`) {
		t.Fatal("generate wrote the routes and not the types")
	}
	if status, probs := checkStepGen(p, false); status != statusOK {
		t.Fatalf("fresh: %s %+v", status, probs)
	}
	if err := os.WriteFile(filepath.Join(p.Root, "app", "page.go"), []byte(strings.Replace(page, "/jogo.js", "/islands/jogo.js", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	status, probs := checkStepGen(p, false)
	if status != statusFailed || len(probs) != 1 || probs[0].File != islands.FileName || probs[0].Code != "E_GEN_STALE" {
		t.Fatalf("a stale %s passed: %s %+v", islands.FileName, status, probs)
	}
	if status, probs := checkStepGen(p, true); status != statusFixed {
		t.Fatalf("--fix: %s %+v", status, probs)
	}
	if !strings.Contains(read(t, types), `"/islands/jogo.js"`) {
		t.Fatal("--fix left the old types")
	}
	if status, _ := checkStepGen(p, false); status != statusOK {
		t.Fatal("still stale after --fix")
	}
}
