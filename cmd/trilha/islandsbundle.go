package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/emersonjoe/trilha/internal/islands"
)

// An island that imports an npm package needs a bundler, and the kit is not
// one (#338). The convention: islands/ is a node project of its own, whose
// package.json has a "build" script. The script writes where TRILHA_OUT says,
// with any bundler; what it wrote becomes public/islands/, whole, and
// islands/bundle.lock records the sources it came from and every file of it.
// Both are committed, so go build needs no node and trilha check can tell an
// old bundle from a current one without running anybody's JavaScript.

const (
	bundleManifest = "islands/package.json"
	bundleLock     = "islands/bundle.lock"
	bundleDir      = "public/islands"
	bundleEnv      = "TRILHA_OUT"
)

// bundle is what islands/package.json says.
type bundle struct {
	root    string
	Scripts struct {
		Build string `json:"build"`
		Watch string `json:"watch"`
	} `json:"scripts"`
	Trilha struct {
		// MaxGzipKB is the budget of one island: its module and what it
		// imports statically, compressed. 0 is no budget.
		MaxGzipKB int `json:"maxGzipKB"`
		// Sources names what the build reads outside islands/, relative to
		// it: files or folders.
		Sources []string `json:"sources"`
	} `json:"trilha"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

// findBundle reads the manifest; nil when the project bundles no island.
func findBundle(root string) (*bundle, error) {
	raw, err := os.ReadFile(filepath.Join(root, bundleManifest))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	b := &bundle{root: root}
	if err := json.Unmarshal(raw, b); err != nil {
		return nil, fmt.Errorf("%s: %w", bundleManifest, err)
	}
	if b.Scripts.Build == "" {
		return nil, nil // a package.json for tsc alone, or for the editor
	}
	return b, nil
}

// command runs one script of the manifest with the package manager whose
// lockfile is there.
func (b *bundle) command(ctx context.Context, script, out string) (*exec.Cmd, error) {
	dir := filepath.Join(b.root, islandsSrc)
	manager := "npm"
	for _, m := range [][2]string{{"pnpm-lock.yaml", "pnpm"}, {"yarn.lock", "yarn"}, {"bun.lock", "bun"}, {"bun.lockb", "bun"}} {
		if _, err := os.Stat(filepath.Join(dir, m[0])); err == nil {
			manager = m[1]
			break
		}
	}
	bin, err := exec.LookPath(manager)
	if err != nil {
		return nil, fmt.Errorf(t("bundle no manager"), manager)
	}
	if _, err := os.Stat(filepath.Join(dir, "node_modules")); err != nil && len(b.Dependencies)+len(b.DevDependencies) > 0 {
		return nil, fmt.Errorf(t("bundle no modules"), manager)
	}
	cmd := exec.CommandContext(ctx, bin, "run", script)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), bundleEnv+"="+out)
	ownGroup(cmd)
	cmd.WaitDelay = 3 * time.Second
	return cmd, nil
}

// build runs the script into an empty folder and puts the result in place of
// public/islands/. A failed build changes nothing.
func (b *bundle) build(ctx context.Context, log io.Writer) (int, error) {
	dst := filepath.Join(b.root, filepath.FromSlash(bundleDir))
	if err := b.owns(dst); err != nil {
		return 0, err
	}
	sources, err := b.sources()
	if err != nil {
		return 0, err
	}
	cache := filepath.Join(b.root, ".trilha", "cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return 0, err
	}
	tmp, err := os.MkdirTemp(cache, "islands-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(tmp)
	cmd, err := b.command(ctx, "build", tmp)
	if err != nil {
		return 0, err
	}
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		return 0, fmt.Errorf(t("bundle failed"), err, out.String())
	}
	files, err := hashTree(tmp)
	if err != nil {
		return 0, err
	}
	hasModule := false
	for name := range files {
		hasModule = hasModule || strings.HasSuffix(name, ".js") || strings.HasSuffix(name, ".mjs")
	}
	if !hasModule {
		return 0, fmt.Errorf(t("bundle empty"), bundleEnv, out.String())
	}
	fmt.Fprint(log, out.String())
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return 0, err
	}
	if err := os.RemoveAll(dst); err != nil {
		return 0, err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return 0, err
	}
	if err := os.Chmod(dst, 0o755); err != nil { // MkdirTemp makes it 0700
		return 0, err
	}
	return len(files), b.writeLock(sources, files)
}

// owns refuses to replace a public/islands/ this build did not write.
func (b *bundle) owns(dst string) error {
	if _, err := os.Stat(filepath.Join(b.root, bundleLock)); err == nil {
		return nil
	}
	entries, err := os.ReadDir(dst)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && len(entries) == 0) {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf(t("bundle not ours"), bundleDir, bundleLock)
}

// leavesIslands finds a path out of islands/ in the build script.
var leavesIslands = regexp.MustCompile(`(?:^|[\s"'=:;&|(])(?:\./)*\.\.(?:[/\\\s"';&|)]|$)`)

// sources is one hash of everything that decides the bundle: islands/, and
// what trilha.sources names outside it.
func (b *bundle) sources() (string, error) {
	files, err := hashTree(filepath.Join(b.root, islandsSrc))
	if err != nil {
		return "", err
	}
	delete(files, path.Base(bundleLock))
	if b.Trilha.Sources == nil && leavesIslands.MatchString(b.Scripts.Build) {
		// The lock would go on matching while the code out there changes.
		return "", errors.New(t("bundle leaves islands"))
	}
	for _, src := range b.Trilha.Sources {
		p := filepath.Join(b.root, islandsSrc, filepath.FromSlash(src))
		if rel, err := filepath.Rel(p, filepath.Join(b.root, filepath.FromSlash(bundleDir))); err != nil || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
			return "", fmt.Errorf(t("bundle source holds output"), src, bundleDir)
		}
		more, err := hashTree(p)
		if errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf(t("bundle source missing"), src)
		}
		if err != nil {
			return "", err
		}
		for name, sum := range more {
			files[path.Join(src, name)] = sum
		}
	}
	h := sha256.New()
	for _, name := range sortedNames(files) {
		fmt.Fprintf(h, "%s %s\n", files[name], name)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// hashTree hashes the files under dir, by slash path, leaving out what a
// package manager or an editor keeps there. Line endings do not count: git
// may change them on the way to a Windows checkout.
func hashTree(dir string) (map[string]string, error) {
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != dir && (d.Name() == "node_modules" || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n")))
		rel, _ := filepath.Rel(dir, p)
		out[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		return nil
	})
	return out, err
}

func sortedNames(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func (b *bundle) writeLock(sources string, files map[string]string) error {
	var sb strings.Builder
	sb.WriteString("# Written by trilha islands build; checked by trilha check. DO NOT EDIT.\n")
	fmt.Fprintf(&sb, "%s %s/\n", sources, islandsSrc)
	for _, name := range sortedNames(files) {
		fmt.Fprintf(&sb, "%s %s/%s\n", files[name], bundleDir, name)
	}
	return os.WriteFile(filepath.Join(b.root, bundleLock), []byte(sb.String()), 0o644)
}

// check says what differs between the lock, the sources and public/islands/,
// without running anything.
func (b *bundle) check() ([]string, error) {
	raw, err := os.ReadFile(filepath.Join(b.root, bundleLock))
	if errors.Is(err, fs.ErrNotExist) {
		return []string{fmt.Sprintf(t("bundle never built"), bundleLock)}, nil
	}
	if err != nil {
		return nil, err
	}
	locked := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		if sum, name, ok := strings.Cut(strings.TrimSpace(line), " "); ok && !strings.HasPrefix(line, "#") {
			locked[name] = sum
		}
	}
	var problems []string
	sources, err := b.sources()
	if err != nil {
		return nil, err
	}
	if locked[islandsSrc+"/"] != sources {
		problems = append(problems, t("bundle sources changed"))
	}
	delete(locked, islandsSrc+"/")
	files, err := hashTree(filepath.Join(b.root, filepath.FromSlash(bundleDir)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	for _, name := range sortedNames(files) {
		full := bundleDir + "/" + name
		switch sum, ok := locked[full]; {
		case !ok:
			problems = append(problems, fmt.Sprintf(t("bundle stranger"), full))
		case sum != files[name]:
			problems = append(problems, fmt.Sprintf(t("bundle edited"), full))
		}
		delete(locked, full)
	}
	for _, name := range sortedNames(locked) {
		problems = append(problems, fmt.Sprintf(t("islands build missing"), name))
	}
	return problems, nil
}

// staticImport is importSpec of the runtime without the dynamic form: what
// the browser downloads before the island mounts.
var staticImport = regexp.MustCompile(`(?:\bfrom\s*|\bimport\s*)["'](\.{1,2}/[^"'\n]+|/[^/"'\n][^"'\n]*)["']`)

// overBudget measures each island the app mounts from the bundle.
func (b *bundle) overBudget() ([]string, error) {
	if b.Trilha.MaxGzipKB <= 0 {
		return nil, nil
	}
	res, err := islands.Scan(filepath.Join(b.root, "app"))
	if err != nil {
		return nil, err
	}
	public := filepath.Join(b.root, "public")
	var problems []string
	done := map[string]bool{}
	for _, is := range res.Islands {
		entry := path.Clean("/" + is.Src)
		if done[entry] || !strings.HasPrefix("public"+entry, bundleDir+"/") {
			continue
		}
		done[entry] = true
		total := 0
		seen, queue := map[string]bool{}, []string{entry}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			if seen[p] {
				continue
			}
			seen[p] = true
			src, err := os.ReadFile(filepath.Join(public, filepath.FromSlash(p)))
			if err != nil {
				continue // missing files are the check's to report
			}
			var z bytes.Buffer
			w := gzip.NewWriter(&z)
			_, _ = w.Write(src)
			_ = w.Close()
			total += z.Len()
			for _, m := range staticImport.FindAllSubmatch(src, -1) {
				dep := string(m[1])
				if !strings.HasPrefix(dep, "/") {
					dep = path.Join(path.Dir(p), dep)
				}
				queue = append(queue, dep)
			}
		}
		if kb := (total + 1023) / 1024; kb > b.Trilha.MaxGzipKB {
			problems = append(problems, fmt.Sprintf(t("bundle over budget"), entry, kb, b.Trilha.MaxGzipKB))
		}
	}
	sort.Strings(problems)
	return problems, nil
}

// develop keeps public/islands/ current while trilha dev runs: a build first
// when it is out of date, then the project's own watch script, or a build at
// every change of islands/ when there is none.
func (b *bundle) develop(ctx context.Context, out io.Writer) {
	rebuild := func() {
		start := time.Now()
		n, err := b.build(ctx, io.Discard)
		switch {
		case ctx.Err() != nil:
		case err != nil:
			fmt.Fprintf(out, "✗ islands: %v\n", err)
		default:
			fmt.Fprintf(out, "✓ %s (%d, %s)\n", bundleDir, n, time.Since(start).Round(time.Millisecond))
		}
	}
	if problems, err := b.check(); err != nil || len(problems) > 0 {
		rebuild()
	}
	if b.Scripts.Watch != "" {
		cmd, err := b.command(ctx, "watch", filepath.Join(b.root, filepath.FromSlash(bundleDir)))
		if err == nil {
			cmd.Stdout, cmd.Stderr = out, out
			err = cmd.Run()
		}
		if ctx.Err() == nil {
			// It ended on its own: the pages keep the last bundle, and
			// whoever is editing has to know that saving does nothing now.
			fmt.Fprintf(out, "✗ "+t("bundle watch ended")+"\n", err)
		}
		return
	}
	last, _ := b.sources()
	tick := time.NewTicker(400 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if now, err := b.sources(); err == nil && now != last {
				last = now
				rebuild()
			}
		}
	}
}
