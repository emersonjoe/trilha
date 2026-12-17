package trilha

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoExternalDeps guards constitution principle II: runtime and CLI depend
// only on the standard library.
func TestNoExternalDeps(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not in PATH")
	}
	out, err := exec.Command("go", "list", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", ".", "./h", "./cmd/trilha").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line != "" && !strings.HasPrefix(line, "github.com/emersonjoe/trilha") {
			t.Errorf("external dependency: %s", line)
		}
	}
}

// Spec 192 (OWASP A08, the class of CVE-2025-55182): the framework never rebuilds objects from
// a client-controlled payload. What the client sends is read into a struct the handler
// declared (Bind, by field), never into a type the payload names — so the packages that
// would make that possible are not imported by any shipped (non-test) file of the main module.
func TestNoPayloadDrivenDeserializationPackages(t *testing.T) {
	banned := map[string]bool{"encoding/gob": true, "plugin": true, "unsafe": true}
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "testdata", ".git", "node_modules":
				return filepath.SkipDir
			}
			if p != "." {
				if _, e := os.Stat(filepath.Join(p, "go.mod")); e == nil {
					return filepath.SkipDir // another module
				}
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		f, e := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if e != nil {
			return e
		}
		for _, im := range f.Imports {
			if banned[strings.Trim(im.Path.Value, `"`)] {
				t.Errorf("%s imports %s", p, im.Path.Value)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
