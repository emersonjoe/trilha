package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const wasmKinds = `// Package todos tem um valor de cada tipo que atravessa.
//
//trilha:wasm maxGzipKB=1
package todos

import (
	"errors"
	"time"

	"example.com/x/dominio"
)

type Lado string

const (
	Esquerda Lado = "esquerda"
	Direita  Lado = "direita"
)

type Ponto struct {
	X    float64 ` + "`json:\"x\"`" + `
	Lado Lado    ` + "`json:\"lado\"`" + `
}

func Soma(a, b int) int                      { return a + b }
func Metade(x float32) float64               { return float64(x) / 2 }
func Troca(l Lado) Lado                      { if l == Esquerda { return Direita }; return Esquerda }
func Nao(b bool) bool                        { return !b }
func Inverte(b []byte) []byte                { for i := range b { b[i] = ^b[i] }; return b }
func Dobro(v []float64) []float64            { for i := range v { v[i] *= 2 }; return v }
func Conta(v []int32) []int32                { return append(v, int32(len(v))) }
func Anda(p Ponto, m map[string]dominio.Peso) (*Ponto, error) {
	if len(m) == 0 { return nil, errors.New("sem peso") }
	p.X += float64(m["a"])
	return &p, nil
}
func Dura(d time.Duration) time.Duration     { return d * 2 }
func Quebra(v []int32) int                   { return int(v[99]) }
func HTTPCode() string                       { return "ok" }
func Nada(delete string)                     {}
func Varios() (int, int)                     { return 1, 2 }
func Canal(c chan int)                       {}
func Muitos(v ...int)                        {}
func escondida()                             {}
`

func wasmProject(t *testing.T) *project {
	t.Helper()
	if testing.Short() {
		t.Skip("compiles for js/wasm")
	}
	t.Setenv("TRILHA_LANG", "en")
	p := islandsProject(t, map[string]string{
		"go.mod":             "module example.com/x\n\ngo 1.22\n",
		"dominio/peso.go":    "package dominio\n\ntype Peso float64\n",
		"wasm/todos/t.go":    wasmKinds,
		"wasm/leia.txt":      "not a package",
		"public/style.css":   "a",
		"public/wasm/meu.js": "// by hand\n",
	})
	if _, err := wasmDir(p.Root); err != nil {
		t.Skip(err)
	}
	return p
}

// Every kind of value crosses the bridge and comes back, an error and a panic
// become exceptions, and the module goes on answering after them (#342).
func TestWasmBridge(t *testing.T) {
	p := wasmProject(t)
	out := filepath.Join(p.Root, "public", "wasm")
	res, err := buildWasm(p.Root, out)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || res[0].name != "todos" || res[0].maxKB != 1 || res[0].gzip < 100<<10 {
		t.Errorf("%+v", res)
	}
	notes := strings.Join(res[0].notes, "\n")
	for _, f := range []string{"Varios", "Canal", "Muitos"} {
		if !strings.Contains(notes, f+" is not in the bridge") {
			t.Errorf("no word about %s: %s", f, notes)
		}
	}
	ts := read(t, filepath.Join(out, "todos.d.ts"))
	for _, want := range []string{
		"soma(a: number, b: number): number;", `troca(l: "esquerda" | "direita"): "esquerda" | "direita";`, "inverte(b: Uint8Array): Uint8Array;",
		"conta(v: Int32Array): Int32Array;", "anda(p: Ponto, m: Record<string, number>): Ponto;", "httpCode(): string;", "nada(arg0: string): void;",
	} {
		if !strings.Contains(ts, want) {
			t.Errorf("missing %s in\n%s", want, ts)
		}
	}
	if status, probs := checkStepWasm(p, false); status != statusFailed || len(probs) != 1 || !strings.Contains(probs[0].Message, "over the 1 KB") {
		t.Errorf("budget: %s %v", status, probs)
	}

	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found: the bridge was compiled and not called")
	}
	put := func(name, src string) {
		if err := os.WriteFile(filepath.Join(out, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("package.json", `{"type":"module"}`)
	put("prova.js", `
import { readFileSync } from "node:fs";
import load from "./todos.js";
const m = await load(readFileSync(new URL("./todos.wasm", import.meta.url)));
const erro = (f) => { try { f(); return "nada"; } catch (e) { return e.message; } };
console.log(JSON.stringify([
  m.soma(2, 40), m.metade(3), m.troca("esquerda"), m.nao(false),
  [...m.inverte(new Uint8Array([0, 255]))], [...m.dobro(new Float64Array([1.5, -2]).subarray(1))], [...m.conta(new Int32Array([-7]))],
  [...m.conta(new Int32Array(0))], m.anda({ x: 1, lado: "direita" }, { a: 2.5 }), erro(() => m.anda({ x: 1 }, {})),
  erro(() => m.quebra(new Int32Array(1))), m.dura(21), m.httpCode(), m.nada("x") === undefined, m === await load(), m.soma(1, 1),
]));
process.exit(0);
`)
	cmd := exec.Command(node, filepath.Join(out, "prova.js"))
	raw, err := cmd.CombinedOutput()
	want := `[42,1.5,"direita",true,[255,0],[-4],[-7,1],[0],{"x":3.5,"lado":"direita"},"sem peso",` +
		`"panic: runtime error: index out of range [99] with length 1",42,"ok",true,true,2]`
	if err != nil || strings.TrimSpace(string(raw)) != want {
		t.Errorf("%v\n got %s\nwant %s", err, raw, want)
	}
}

// What is made is not committed, a second build writes nothing, and a package
// that is gone takes its files along, and only its files.
func TestWasmOutputIsKeptTidy(t *testing.T) {
	p := wasmProject(t)
	out := filepath.Join(p.Root, "public", "wasm")
	if _, err := buildWasm(p.Root, out); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(out, ".gitignore")); !strings.HasSuffix(got, "\n*\n") {
		t.Errorf(".gitignore: %q", got)
	}
	st, _ := os.Stat(filepath.Join(out, "todos.wasm"))
	if err := os.Rename(filepath.Join(p.Root, "wasm/todos"), filepath.Join(p.Root, "wasm/outro")); err != nil {
		t.Fatal(err)
	}
	if _, err := buildWasm(p.Root, out); err != nil {
		t.Fatal(err)
	}
	for f, there := range map[string]bool{"todos.wasm": false, "todos.js": false, "todos.d.ts": false, "outro.wasm": true, "meu.js": true, "wasm_exec.js": true} {
		if _, err := os.Stat(filepath.Join(out, f)); (err == nil) != there {
			t.Errorf("%s: %v, want there=%v", f, err, there)
		}
	}
	again, _ := os.Stat(filepath.Join(out, "outro.wasm"))
	if _, err := buildWasm(p.Root, out); err != nil {
		t.Fatal(err)
	}
	if now, _ := os.Stat(filepath.Join(out, "outro.wasm")); st == nil || !now.ModTime().Equal(again.ModTime()) {
		t.Error("the same bytes were written again; trilha dev would reload for ever")
	}

	if err := os.WriteFile(filepath.Join(p.Root, "wasm/outro/ruim.go"), []byte("package todos\n\nfunc Ruim() int { return \"x\" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := buildWasm(p.Root, out); err == nil || !strings.Contains(err.Error(), "ruim.go:3") {
		t.Errorf("the compiler's message is lost: %v", err)
	}
}
