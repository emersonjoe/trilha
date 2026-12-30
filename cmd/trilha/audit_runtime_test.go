package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emersonjoe/trilha/internal/scaffold"
	"github.com/emersonjoe/trilha/ui"
)

// The runtime of another version is a file that exists and an island that
// breaks in the browser: the page asks for what it cannot do (found by the
// first app that upgraded to island.asset).
func TestAuditIslandRuntimeOfAnotherVersion(t *testing.T) {
	t.Setenv("TRILHA_LANG", "en")
	current := string(ui.Asset("ui.island.js"))
	// What a version before island.asset had: no word about data-trilha-assets.
	old := strings.ReplaceAll(current, "data-trilha-assets", "data-nada")
	page := func(extra string) string {
		return "package app\n\nfunc Page(c *trilha.Ctx) (h.Node, error) { return c.Island(\"/jogo.js\", nil" + extra + "), nil }\n"
	}
	const assets = `, c.IslandAssets("/modelos/*")`
	for _, c := range []struct{ name, runtime, extra, level string }{
		{"stamped, current", scaffold.StampUI(current), assets, "ok"},
		{"copied by hand, current", current, assets, "ok"},
		{"current on a Windows checkout", strings.ReplaceAll(scaffold.StampUI(current), "\n", "\r\n"), assets, "ok"},
		{"stamped, old: trilha ui updates it", scaffold.StampUI(old), "", "critical"},
		{"copied by hand, old, and the page needs the new one", old, assets, "critical"},
		{"the project's own, and it does what the page asks", current + "\n// mine\n", assets, "warn"},
		{"the project's own, and the page asks for nothing new", old, "", "warn"},
	} {
		p := islandsProject(t, map[string]string{"app/page.go": page(c.extra), "public/ui.island.js": c.runtime})
		level := ""
		for _, k := range runAudit(p, false) {
			if strings.Contains(k.title, "ui.island.js") {
				level = k.level
				if k.level != "ok" && !strings.Contains(k.hint, "trilha ui") {
					t.Errorf("%s: the hint does not say what to run: %s", c.name, k.hint)
				}
			}
		}
		if level != c.level {
			t.Errorf("%s: %q, want %q", c.name, level, c.level)
		}
	}
}

// trilha ui <file> touches that file and no other.
func TestUIOneFile(t *testing.T) {
	root := t.TempDir()
	dst := filepath.Join(root, "public", "ui.island.js")
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte("// old, with no header\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if res, err := scaffold.WriteUI(root, false, false, false, "ui.island.js"); err != scaffold.ErrUIModified || len(res) != 1 {
		t.Fatal(res, err)
	}
	if res, err := scaffold.WriteUI(root, true, false, false, "ui.island.js"); err != nil || len(res) != 1 || res[0].Action != scaffold.UIUpdated {
		t.Fatal(res, err)
	}
	if got, _ := os.ReadDir(filepath.Dir(dst)); len(got) != 1 {
		t.Fatalf("%d files in public/", len(got))
	}
	for _, args := range [][]string{{"ui.nada.js"}, {"--force", "ui.nada.js"}} {
		if err := uiNames(args); err == nil {
			t.Errorf("%q is a kit file?", args)
		}
	}
}
