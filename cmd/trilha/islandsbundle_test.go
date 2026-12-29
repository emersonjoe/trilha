package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeNPM stands in for the package manager and the bundler: `npm run build`
// writes every islands/src/*.ts as a module under TRILHA_OUT. A source with
// "erro" fails, one with "nada" writes nothing. `npm run watch` starts a child
// that keeps a file growing, as a real watcher behind npm and a shell would.
const fakeNPMSource = `package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	out := os.Getenv("TRILHA_OUT")
	if len(os.Args) > 1 && os.Args[1] == "child" {
		for i := 0; i < 600; i++ {
			f, _ := os.OpenFile(filepath.Join(out, "beat.js"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			f.WriteString("//\n")
			f.Close()
			time.Sleep(10 * time.Millisecond)
		}
		return
	}
	if os.Args[2] == "watch" {
		cmd := exec.Command(os.Args[0], "child")
		cmd.Run()
		return
	}
	files, _ := filepath.Glob("src/*.ts")
	for _, p := range files {
		src, _ := os.ReadFile(p)
		if strings.Contains(string(src), "erro") {
			fmt.Println(filepath.ToSlash(p) + ": error")
			os.Exit(1)
		}
		if strings.Contains(string(src), "nada") {
			continue
		}
		os.WriteFile(filepath.Join(out, strings.TrimSuffix(filepath.Base(p), ".ts")+".js"), src, 0o644)
	}
}
`

func fakeNPM(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join(dir, "npm.go")
	if err := os.WriteFile(src, []byte(fakeNPMSource), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "npm")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, src)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GO111MODULE=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build fake npm: %s", out)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func bundleProject(t *testing.T, manifest string, files map[string]string) *bundle {
	t.Helper()
	all := map[string]string{"islands/package.json": manifest, "islands/node_modules/three/index.js": "x"}
	for k, v := range files {
		all[k] = v
	}
	p := islandsProject(t, all)
	b, err := findBundle(p.Root)
	if err != nil || b == nil {
		t.Fatalf("findBundle: %v %v", b, err)
	}
	return b
}

func put(t *testing.T, b *bundle, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(b.root, filepath.FromSlash(name)), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func wantProblems(t *testing.T, b *bundle, want ...string) {
	t.Helper()
	got, err := b.check()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("problems %q, want %q", got, want)
	}
	for i := range want {
		if !strings.Contains(got[i], want[i]) {
			t.Errorf("problem %q, want %q", got[i], want[i])
		}
	}
}

const buildOnly = `{"scripts":{"build":"x"}}`

// The folder is replaced whole, so a chunk of the last build never ships with
// this one; and the check needs neither node nor the bundler.
func TestBundleReplacesTheFolderAndLocksIt(t *testing.T) {
	t.Setenv("TRILHA_LANG", "en")
	fakeNPM(t)
	b := bundleProject(t, buildOnly, map[string]string{"islands/src/jogo.ts": "export default 1", "islands/src/velho.ts": "2", "public/style.css": "x"})
	wantProblems(t, b, "never built")
	if n, err := b.build(context.Background(), io.Discard); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	wantProblems(t, b)

	if err := os.Remove(filepath.Join(b.root, "islands/src/velho.ts")); err != nil {
		t.Fatal(err)
	}
	wantProblems(t, b, "islands/ changed")
	if n, err := b.build(context.Background(), io.Discard); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if _, err := os.Stat(filepath.Join(b.root, "public/islands/velho.js")); err == nil {
		t.Fatal("the module of a source that is gone still ships")
	}
	read(t, filepath.Join(b.root, "public/style.css"))

	t.Setenv("PATH", "") // from here on, no node
	put(t, b, "islands/src/jogo.ts", "export default 1\r\n")
	wantProblems(t, b, "islands/ changed")
	put(t, b, "islands/src/jogo.ts", "export default 1")
	put(t, b, "islands/node_modules/three/index.js", "another install")
	wantProblems(t, b)
	put(t, b, "public/islands/jogo.js", "patched by hand")
	put(t, b, "public/islands/novo.js", "3")
	wantProblems(t, b, "jogo.js: changed after", "novo.js: not written")
}

func TestBundleFailsWithoutTouchingWhatWorks(t *testing.T) {
	t.Setenv("TRILHA_LANG", "en")
	fakeNPM(t)
	b := bundleProject(t, buildOnly, map[string]string{"islands/src/jogo.ts": "boa"})
	if _, err := b.build(context.Background(), io.Discard); err != nil {
		t.Fatal(err)
	}
	for src, want := range map[string]string{"erro": "src/jogo.ts: error", "nada": "TRILHA_OUT"} {
		put(t, b, "islands/src/jogo.ts", src)
		if _, err := b.build(context.Background(), io.Discard); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", src, err, want)
		}
		if got := read(t, filepath.Join(b.root, "public/islands/jogo.js")); got != "boa" {
			t.Errorf("%s: a failed build left %q", src, got)
		}
	}

	other := bundleProject(t, buildOnly, map[string]string{"islands/src/a.ts": "1", "public/islands/meu.js": "by hand"})
	if _, err := other.build(context.Background(), io.Discard); err == nil || !strings.Contains(err.Error(), "move them away") {
		t.Errorf("it would have deleted somebody's folder: %v", err)
	}
	read(t, filepath.Join(other.root, "public/islands/meu.js"))
}

// The budget is what the browser downloads before the island mounts: the
// module and its static imports, not what an import() asks for later.
func TestBundleBudget(t *testing.T) {
	t.Setenv("TRILHA_LANG", "en")
	noise := func(n int) string { // does not compress to nothing
		var sb strings.Builder
		for i, x := 0, uint32(1); i < n; i++ {
			x = x*1664525 + 1013904223
			sb.WriteByte("0123456789abcdef"[x>>28])
		}
		return "//" + sb.String()
	}
	files := map[string]string{
		"app/page.go":               "package app\n\nfunc Page(c *trilha.Ctx) (h.Node, error) { return c.Island(\"/islands/jogo.js\", nil), nil }\n",
		"public/islands/jogo.js":    `import{a}from"./chunk-A.js";import"./lado.js";const f=()=>import("./tarde.js");export default a`,
		"public/islands/chunk-A.js": noise(20 << 10), "public/islands/lado.js": noise(10 << 10), "public/islands/tarde.js": noise(400 << 10),
	}
	for max, over := range map[string]bool{"5": true, "60": false, "0": false} {
		b := bundleProject(t, `{"scripts":{"build":"x"},"trilha":{"maxGzipKB":`+max+`}}`, files)
		got, err := b.overBudget()
		if err != nil || (len(got) == 1) != over {
			t.Errorf("max %s: %v %v", max, got, err)
		}
		if over && !strings.Contains(got[0], "/islands/jogo.js: ") {
			t.Errorf("which island? %v", got)
		}
	}
}

// A package.json for something else keeps the tsc build in charge.
func TestNoBuildScriptIsNotABundle(t *testing.T) {
	for _, m := range []string{`{}`, `{"scripts":{"lint":"x"}}`} {
		p := islandsProject(t, map[string]string{"islands/package.json": m})
		if b, err := findBundle(p.Root); b != nil || err != nil {
			t.Errorf("%s: %v %v", m, b, err)
		}
	}
	p := islandsProject(t, map[string]string{"islands/package.json": `{`})
	if _, err := findBundle(p.Root); err == nil || !strings.Contains(err.Error(), "islands/package.json") {
		t.Errorf("a broken manifest: %v", err)
	}
}

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}
func (l *lockedBuffer) String() string { l.mu.Lock(); defer l.mu.Unlock(); return l.b.String() }

func waitUntil(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("never happened: %s", what)
}

// Without a watch script, trilha dev builds at every change.
func TestBundleDevelopRebuildsOnChange(t *testing.T) {
	fakeNPM(t)
	b := bundleProject(t, buildOnly, map[string]string{"islands/src/jogo.ts": "um"})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); b.develop(ctx, &lockedBuffer{}) }()
	is := func(want string) func() bool {
		return func() bool {
			got, _ := os.ReadFile(filepath.Join(b.root, "public/islands/jogo.js"))
			return string(got) == want
		}
	}
	waitUntil(t, "the first build", is("um"))
	time.Sleep(50 * time.Millisecond)
	put(t, b, "islands/src/jogo.ts", "dois")
	waitUntil(t, "the build of the change", is("dois"))
	cancel()
	<-done
}

// The watcher is a grandchild — npm, then the script — and it goes away with
// trilha dev. Left behind it would keep writing to public/islands/.
func TestBundleWatchEndsWithDev(t *testing.T) {
	fakeNPM(t)
	b := bundleProject(t, `{"scripts":{"build":"x","watch":"y"}}`, map[string]string{"islands/src/jogo.ts": "um"})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); b.develop(ctx, &lockedBuffer{}) }()
	beat := func() int64 {
		st, err := os.Stat(filepath.Join(b.root, "public/islands/beat.js"))
		if err != nil {
			return 0
		}
		return st.Size()
	}
	waitUntil(t, "the watcher is alive", func() bool { return beat() > 0 })
	cancel()
	<-done
	time.Sleep(50 * time.Millisecond)
	was := beat()
	time.Sleep(150 * time.Millisecond)
	if now := beat(); now != was {
		t.Fatalf("the watcher outlived trilha dev: %d → %d bytes", was, now)
	}
}

// A project whose client code lives outside islands/ — the node project at the
// root of the repository, the app in web/ — names it, and a change there makes
// the bundle old like any other (#338, found by the first game bundled).
func TestBundleSourcesOutsideIslands(t *testing.T) {
	t.Setenv("TRILHA_LANG", "en")
	fakeNPM(t)
	b := bundleProject(t, `{"scripts":{"build":"npm --prefix ../client run build"},"trilha":{"sources":["../client/src","../client/vite.config.ts"]}}`,
		map[string]string{"islands/src/jogo.ts": "1", "client/src/a.ts": "1", "client/src/node_modules/x.js": "1", "client/vite.config.ts": "1", "client/README": "1"})
	if _, err := b.build(context.Background(), io.Discard); err != nil {
		t.Fatal(err)
	}
	wantProblems(t, b)
	put(t, b, "client/README", "2")
	put(t, b, "client/src/node_modules/x.js", "2")
	wantProblems(t, b)
	for _, name := range []string{"client/src/a.ts", "client/vite.config.ts"} {
		put(t, b, name, "2")
		wantProblems(t, b, "trilha.sources")
		put(t, b, name, "1")
		wantProblems(t, b)
	}

	for want, trilha := range map[string]string{
		"does not exist": `{"sources":["../client/nada"]}`,
		"holds the":      `{"sources":[".."]}`,
		"leaves islands": `{}`,
	} {
		put(t, b, "islands/package.json", `{"scripts":{"build":"npm --prefix ../client run build"},"trilha":`+trilha+`}`)
		bad, err := findBundle(b.root)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := bad.check(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("check with %s: %v, want %q", trilha, err, want)
		}
		if _, err := bad.build(context.Background(), io.Discard); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("build with %s: %v, want %q", trilha, err, want)
		}
	}
	// A dot inside a name, or a glob, is not a way out.
	for _, script := range []string{"vite build", "node a..b.mjs", "node ./x.mjs --to=dist...", "esbuild src/*.ts"} {
		if leavesIslands.MatchString(script) {
			t.Errorf("%q does not leave islands/", script)
		}
	}
}

// npm install makes no node_modules when there is nothing to install, so
// asking for the folder would be asking for the impossible.
func TestBundleWithoutDependenciesNeedsNoModules(t *testing.T) {
	t.Setenv("TRILHA_LANG", "en")
	fakeNPM(t)
	b := bundleProject(t, buildOnly, map[string]string{"islands/src/jogo.ts": "1"})
	if err := os.RemoveAll(filepath.Join(b.root, "islands/node_modules")); err != nil {
		t.Fatal(err)
	}
	if _, err := b.build(context.Background(), io.Discard); err != nil {
		t.Fatal(err)
	}
	put(t, b, "islands/package.json", `{"scripts":{"build":"x"},"devDependencies":{"vite":"8"}}`)
	b, _ = findBundle(b.root)
	if _, err := b.build(context.Background(), io.Discard); err == nil || !strings.Contains(err.Error(), "npm install inside islands/") {
		t.Fatalf("with a dependency: %v", err)
	}
}
