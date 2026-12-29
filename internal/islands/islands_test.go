package islands

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden file")

const (
	appDir     = "../../testdata/islands/app"
	goldenPath = "../../testdata/islands/islands.d.ts"
)

func scan(t *testing.T) *Result {
	t.Helper()
	r, err := Scan(appDir)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestGolden(t *testing.T) {
	got := scan(t).TypeScript()
	if *update {
		if err := os.WriteFile(goldenPath, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("islands.d.ts changed; run make golden\n--- got ---\n%s", got)
	}
}

// The same app read twice gives the same file: the generated file is committed,
// so a map walked in a different order would show up as a diff.
func TestDeterministic(t *testing.T) {
	first := scan(t).TypeScript()
	for i := 0; i < 5; i++ {
		if got := scan(t).TypeScript(); got != first {
			t.Fatal("two reads of the same app disagree")
		}
	}
}

// The props of an island are read from the struct, with the names encoding/json
// uses and the types JSON.parse gives back.
func TestPropsComeFromTheStruct(t *testing.T) {
	ts := scan(t).TypeScript()
	for _, want := range []string{
		`"/editor.js": EditorProps;`,
		"wpm: number;",                    // int
		"status: string;",                 // a defined string type
		"tags: string[];",                 // slice
		"draft?: Revision;",               // pointer plus omitempty, and a nested interface
		"counts: Record<string, number>;", // map
		"raw: string;",                    // []byte is base64
		"size: { rows: number };",         // anonymous struct
		"name: string;",                   // embedded, flattened the way encoding/json does
		"email?: string;",                 // omitempty
		"at: string;",                     // time.Time
		"prev?: Revision;",                // a struct that points at itself
		"/** WPM is the reading speed shown under the counter. */",
		"/** EditorProps is everything the editor needs to take over the textarea. */",
	} {
		if !strings.Contains(ts, want) {
			t.Errorf("missing %q in:\n%s", want, ts)
		}
	}
	for _, gone := range []string{"Secret", "internal"} {
		if strings.Contains(ts, gone) {
			t.Errorf("%q is not in the JSON, so it is not in the types", gone)
		}
	}
}

// What the reader cannot name it says out loud, and the island still exists:
// props typed unknown is a missing type, not a broken build.
func TestUnknownPropsAreANote(t *testing.T) {
	r := scan(t)
	var chart Island
	for _, is := range r.Islands {
		if is.Src == "/chart.js" {
			chart = is
		}
	}
	if chart.Src == "" || chart.Type != "" {
		t.Fatalf("the map literal should have no type: %+v", chart)
	}
	if len(r.Notes) != 1 || !strings.Contains(r.Notes[0], "/chart.js") {
		t.Fatalf("notes: %v", r.Notes)
	}
	ts := r.TypeScript()
	if !strings.Contains(ts, `"/chart.js": unknown;`) {
		t.Errorf("the island is still declared:\n%s", ts)
	}
	if !strings.Contains(ts, "// note: ") {
		t.Errorf("the note is not in the file:\n%s", ts)
	}
}

// An island with no props at all is not a mistake, so it gets no note.
func TestNilPropsIsNotANote(t *testing.T) {
	ts := scan(t).TypeScript()
	if !strings.Contains(ts, `"/clock.js": unknown;`) {
		t.Errorf("the island with nil props is missing:\n%s", ts)
	}
	if strings.Contains(ts, "/clock.js are not a struct") {
		t.Error("nil props got a note it did not deserve")
	}
}

// The file describes the island object too, so the module can be checked
// without the app declaring the framework's own contract.
func TestRuntimeIsDeclared(t *testing.T) {
	ts := scan(t).TypeScript()
	for _, want := range []string{
		"export interface TrilhaIsland<A extends string = string> {",
		"asset(path: A): string;",
		"csrf(): string;",
		"readonly signal: AbortSignal;",
		"post<T = unknown>(url: string, data?: unknown): Promise<T>;",
		"swap(url: string, id?: string): Promise<boolean>;",
		"export interface IslandInvalid extends IslandError {",
		"readonly fields: Record<string, string>;",
		"export type IslandMount<S extends keyof TrilhaIslandProps> = (",
		Header,
	} {
		if !strings.Contains(ts, want) {
			t.Errorf("missing %q", want)
		}
	}
}

// An app with no app/ directory has nothing to declare, and that is not an error.
func TestMissingAppDir(t *testing.T) {
	r, err := Scan("../../testdata/islands/nope")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Islands) != 0 {
		t.Fatalf("islands: %v", r.Islands)
	}
	if !strings.Contains(r.TypeScript(), "[src: string]: unknown;") {
		t.Error("an empty map should still let a module be typed")
	}
}

// #299: a props field whose type comes from another package of the same
// module — the client trilha client wrote in internal/api — is typed, and so
// is what that package reaches in turn. A type from outside the module is
// still unknown, but the generator says which and why instead of keeping
// quiet.
func TestPropsFromOtherPackagesOfTheModule(t *testing.T) {
	r, err := Scan("../../testdata/islandsmod/app")
	if err != nil {
		t.Fatal(err)
	}
	ts := r.TypeScript()
	for _, want := range []string{
		`"/jogo.js": Props;`,
		"fila: Card[];",
		"atual?: Card;",
		"nivel: number;",
		"sessao: unknown;",
		"export interface Card {",
		"frente: string;",
		"tags: Tag[];",
		"export interface Tag {",
		"nome: string;",
	} {
		if !strings.Contains(ts, want) {
			t.Errorf("islands.d.ts lacks %q:\n%s", want, ts)
		}
	}
	notes := strings.Join(r.Notes, "\n")
	if !strings.Contains(notes, "uuid.UUID") || !strings.Contains(notes, "github.com/google/uuid") {
		t.Errorf("a type from outside the module turned unknown in silence; notes:\n%s", notes)
	}
	if strings.Count(notes, "uuid.UUID") != 1 {
		t.Errorf("the same note twice:\n%s", notes)
	}
}

// #303: the props are typed by the type of the expression, not only by a
// literal in the call — a variable, a pointer to it, a var declaration, a
// parameter, a conversion, a function of the app that returns the struct.
func TestPropsTypedByTheExpression(t *testing.T) {
	r := scan(t)
	want := map[string]string{
		"/jogo/pares.js":      "PropsDoJogo",
		"/jogo/lacuna.js":     "PropsDoJogo",
		"/jogo/blocos.js":     "PropsDoJogo",
		"/jogo/convertida.js": "PropsDoJogo",
		"/jogo/parametro.js":  "PropsDoJogo",
		"/jogo/contagem.js":   "Contagem",
	}
	for _, is := range r.Islands {
		if w, ok := want[is.Src]; ok {
			if is.From != w {
				t.Errorf("%s: typed %q, want %q", is.Src, is.From, w)
			}
			delete(want, is.Src)
		}
	}
	if len(want) > 0 {
		t.Errorf("islands not found: %v", want)
	}
	if notes := strings.Join(r.Notes, "\n"); strings.Contains(notes, "/jogo/") {
		t.Errorf("a typed island still has a note:\n%s", notes)
	}
}

// A defined string with constants is a closed list, and the module sees the
// values and not just "string" (#348).
func TestStringConstantsBecomeAUnion(t *testing.T) {
	root := t.TempDir()
	for name, src := range map[string]string{
		"go.mod": "module x\n",
		"app/page.go": `package app
import "x/domain"
type Quality string
const (
	Low  Quality = "low"
	High Quality = "high"
	Same Quality = "high"
	count = 3
)
type Free string
type P struct {
	Quality Quality        ` + "`json:\"quality\"`" + `
	All     []Quality      ` + "`json:\"all\"`" + `
	Side    domain.Side    ` + "`json:\"side\"`" + `
	Free    Free           ` + "`json:\"free\"`" + `
}
func Page(c *trilha.Ctx) (h.Node, error) { return c.Island("/g.js", P{}), nil }`,
		"domain/side.go": `package domain
type Side string
const Left Side = "left"
const Right Side = "right"`,
	} {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r, err := Scan(filepath.Join(root, "app"))
	if err != nil {
		t.Fatal(err)
	}
	ts := r.TypeScript()
	for _, want := range []string{`quality: "low" | "high";`, `all: ("low" | "high")[];`, `side: "left" | "right";`, "free: string;"} {
		if !strings.Contains(ts, want) {
			t.Errorf("missing %s in\n%s", want, ts)
		}
	}
}

// island.asset is typed with the files of the folders c.IslandAssets names, so
// a path with a typo does not compile; a folder that is not in public/ keeps
// its shape, and a pattern the reader cannot see leaves the type open (#343).
func TestAssetsAreTyped(t *testing.T) {
	root := t.TempDir()
	for name, src := range map[string]string{
		"app/page.go": `package app
func Page(c *trilha.Ctx) (h.Node, error) {
	return h.Div(c.Island("/game.js", nil, c.IslandAssets("/models/**", "/audio/*"), h.P()),
		c.Island("/open.js", nil, c.IslandAssets(folders...)), c.Island("/none.js", nil)), nil
}`,
		"public/models/hero.glb": "", "public/models/skins/red.png": "", "public/models/.hidden": "", "public/other.txt": "",
		"public/models/hero.glb.gz": "", "public/models/hero.glb.br": "", "public/models/hero.d.ts": "",
	} {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r, err := Scan(filepath.Join(root, "app"))
	if err != nil {
		t.Fatal(err)
	}
	want := "export interface TrilhaIslandAssets {\n" +
		"  \"/game.js\": \"/models/hero.glb\" | \"/models/skins/red.png\" | `/audio/${string}`;\n}\n"
	if ts := r.TypeScript(); !strings.Contains(ts, want) {
		t.Errorf("want\n%s\nin\n%s", want, ts)
	}
}
