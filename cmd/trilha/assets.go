package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/emersonjoe/trilha/blob"
	"github.com/emersonjoe/trilha/internal/assets"
)

// Files too big for the binary (#346). A folder of public/ with an empty
// .external file is left out of it; the manifest that takes its place is
// written by trilha build, and trilha assets push sends the files to the bucket
// or the folder a CDN reads.

// externalFolders lists the marked folders as URL prefixes: "/models/".
func externalFolders(root string) ([]string, error) {
	public := filepath.Join(root, "public")
	var out []string
	err := filepath.WalkDir(public, func(p string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil || d.IsDir() || d.Name() != assets.ExternalMark {
			return err
		}
		rel, err := filepath.Rel(public, filepath.Dir(p))
		if err != nil {
			return err
		}
		if rel == "." {
			return errors.New(t("assets root external"))
		}
		out = append(out, "/"+filepath.ToSlash(rel)+"/")
		return nil
	})
	return out, err
}

func isExternal(folders []string, urlPath string) bool {
	for _, f := range folders {
		if strings.HasPrefix(urlPath, f) {
			return true
		}
	}
	return false
}

// externalManifest lists the files of the marked folders. A folder that is
// empty on this machine — a CI without the heavy files — keeps what the
// committed manifest says about it.
func externalManifest(root string, folders []string) (assets.Manifest, error) {
	old := assets.Manifest{}
	raw, err := os.ReadFile(filepath.Join(root, "public", assets.ManifestFile))
	if err == nil {
		err = json.Unmarshal(raw, &old)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("public/%s: %w", assets.ManifestFile, err)
	}
	out := assets.Manifest{}
	for _, f := range folders {
		n := 0
		dir := filepath.Join(root, "public", filepath.FromSlash(f))
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if strings.HasPrefix(d.Name(), ".") {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				return nil
			}
			file, err := os.Open(p)
			if err != nil {
				return err
			}
			defer file.Close()
			v, err := assets.VersionOf(file)
			if err != nil {
				return err
			}
			st, err := file.Stat()
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(dir, p)
			if err != nil {
				return err
			}
			out[f+filepath.ToSlash(rel)] = assets.Entry{V: v, Size: st.Size()}
			n++
			return nil
		})
		if err != nil {
			return nil, err
		}
		if n == 0 {
			for name, e := range old {
				if strings.HasPrefix(name, f) {
					out[name] = e
				}
			}
		}
	}
	return out, nil
}

// writeManifest keeps public/assets.manifest.json current, and gone when no
// folder is marked. encoding/json sorts the keys, so the same files write the
// same bytes.
func writeManifest(root string) (assets.Manifest, error) {
	folders, err := externalFolders(root)
	if err != nil {
		return nil, err
	}
	file := filepath.Join(root, "public", assets.ManifestFile)
	if len(folders) == 0 {
		if err := os.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		return nil, nil
	}
	m, err := externalManifest(root, folders)
	if err != nil {
		return nil, err
	}
	raw := encodeManifest(m)
	if old, err := os.ReadFile(file); err == nil && bytes.Equal(old, raw) {
		return m, nil
	}
	return m, os.WriteFile(file, raw, 0o644)
}

func encodeManifest(m assets.Manifest) []byte {
	raw, _ := json.MarshalIndent(m, "", " ") // strings and numbers always encode
	return append(raw, '\n')
}

// assetTarget is where push sends the files. The names are the URL paths and
// not digests: a .gltf points at its .bin by a relative path.
type assetTarget interface {
	put(ctx context.Context, name string, r io.Reader, size int64, ctype string) error
	get(ctx context.Context, name string) (io.ReadCloser, error)
	size(ctx context.Context, name string) (int64, error)
}

func openTarget(dest string) (assetTarget, error) {
	if !strings.HasPrefix(dest, "s3://") {
		if strings.Contains(dest, "://") {
			return nil, fmt.Errorf(t("assets bad dest"), dest)
		}
		return folderTarget(dest), nil
	}
	u, err := url.Parse(dest)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf(t("assets bad dest"), dest)
	}
	q := u.Query()
	s := &blob.S3{
		Bucket: u.Host, Region: q.Get("region"), Endpoint: q.Get("endpoint"),
		PathStyle: q.Get("path_style") == "1" || (q.Get("endpoint") != "" && !q.Has("path_style")),
		Key:       os.Getenv("AWS_ACCESS_KEY_ID"), Secret: os.Getenv("AWS_SECRET_ACCESS_KEY"), Session: os.Getenv("AWS_SESSION_TOKEN"),
		CacheControl: "public, max-age=31536000, immutable",
		HTTP:         &http.Client{}, // no deadline: a texture pack over a slow line is not a hang
	}
	if s.Region == "" {
		s.Region = "us-east-1"
	}
	if s.Key == "" || s.Secret == "" {
		return nil, errors.New(t("assets no keys"))
	}
	return s3Target{s, strings.Trim(u.Path, "/")}, nil
}

type s3Target struct {
	s      *blob.S3
	prefix string
}

// key escapes each segment: blob signs and sends the path as it is given.
func (t s3Target) key(name string) string {
	parts := strings.Split(strings.Trim(path.Join(t.prefix, name), "/"), "/")
	for i, p := range parts {
		parts[i] = strings.ReplaceAll(url.PathEscape(p), "+", "%2B")
	}
	return strings.Join(parts, "/")
}

func (t s3Target) put(ctx context.Context, name string, r io.Reader, size int64, ctype string) error {
	s := *t.s
	if name == "/"+assets.ManifestFile {
		s.CacheControl = "no-cache"
	}
	return s.Put(ctx, t.key(name), r, size, ctype)
}

func (t s3Target) get(ctx context.Context, name string) (io.ReadCloser, error) {
	r, err := t.s.Get(ctx, t.key(name))
	if errors.Is(err, blob.ErrNotFound) {
		err = fs.ErrNotExist
	}
	return r, err
}

func (t s3Target) size(ctx context.Context, name string) (int64, error) {
	i, err := t.s.Stat(ctx, t.key(name))
	if errors.Is(err, blob.ErrNotFound) {
		err = fs.ErrNotExist
	}
	return i.Size, err
}

type folderTarget string

func (t folderTarget) file(name string) string {
	return filepath.Join(string(t), filepath.FromSlash(name))
}

func (t folderTarget) put(_ context.Context, name string, r io.Reader, _ int64, _ string) error {
	dst := t.file(name)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".partial-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, r)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(tmp.Name(), 0o644)
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}

func (t folderTarget) get(_ context.Context, name string) (io.ReadCloser, error) {
	return os.Open(t.file(name))
}

func (t folderTarget) size(_ context.Context, name string) (int64, error) {
	st, err := os.Stat(t.file(name))
	if err != nil {
		return 0, err
	}
	return st.Size(), nil
}

func cmdAssets(args []string) error {
	fset := flag.NewFlagSet("assets", flag.ContinueOnError)
	check := fset.Bool("check", false, t("flag assets check"))
	var pos, flags []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
		} else {
			pos = append(pos, a)
		}
	}
	if err := fset.Parse(flags); err != nil {
		return usageError{err}
	}
	if len(pos) != 2 || pos[0] != "push" {
		return usageError{errors.New(t("assets usage"))}
	}
	p, err := findProject()
	if err != nil {
		return err
	}
	to, err := openTarget(pos[1])
	if err != nil {
		return err
	}
	return pushAssets(context.Background(), p.Root, to, *check, os.Stdout)
}

func pushAssets(ctx context.Context, root string, to assetTarget, check bool, out io.Writer) error {
	m, err := writeManifest(root)
	if err != nil {
		return err
	}
	if len(m) == 0 {
		return errors.New(t("assets none"))
	}
	there := assets.Manifest{}
	r, err := to.get(ctx, "/"+assets.ManifestFile)
	switch {
	case err == nil:
		err = json.NewDecoder(r).Decode(&there)
		r.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", assets.ManifestFile, err)
		}
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)

	if check {
		missing := each(names, func(n string) error {
			size, err := to.size(ctx, n)
			switch {
			case errors.Is(err, fs.ErrNotExist):
				return fmt.Errorf(t("assets missing"), n)
			case err != nil:
				return fmt.Errorf("%s: %w", n, err)
			case there[n] != m[n] || size != m[n].Size:
				return fmt.Errorf(t("assets old"), n)
			}
			return nil
		})
		for _, e := range missing {
			fmt.Fprintln(out, "✗", e)
		}
		if len(missing) > 0 {
			return fmt.Errorf(t("assets check failed"), len(missing))
		}
		fmt.Fprintf(out, t("assets check ok"), len(names))
		return nil
	}

	var changed []string
	for _, n := range names {
		if there[n] != m[n] {
			changed = append(changed, n)
		}
	}
	public := filepath.Join(root, "public")
	failed := each(changed, func(n string) error {
		f, err := os.Open(filepath.Join(public, filepath.FromSlash(n)))
		if err != nil {
			return err // listed by a committed manifest, and not on this machine
		}
		defer f.Close()
		ctype := assets.Types[strings.ToLower(path.Ext(n))]
		if ctype == "" {
			ctype = "application/octet-stream"
		}
		if err := to.put(ctx, n, f, m[n].Size, ctype); err != nil {
			return fmt.Errorf("%s: %w", n, err)
		}
		return nil
	})
	if len(failed) > 0 {
		return errors.Join(failed...)
	}
	// The manifest goes last, so a push that stopped halfway starts again from
	// what is really there. What left the project stays: a page still open may
	// ask for it.
	for n, e := range there {
		if _, ok := m[n]; !ok {
			m[n] = e
		}
	}
	raw := encodeManifest(m)
	if len(changed) > 0 || len(there) == 0 {
		if err := to.put(ctx, "/"+assets.ManifestFile, bytes.NewReader(raw), int64(len(raw)), "application/json"); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, t("assets pushed"), len(changed), len(names)-len(changed))
	return nil
}

// each runs f over the names, eight at a time, and returns what failed, in the
// order of the names.
func each(names []string, f func(string) error) []error {
	errs := make([]error, len(names))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 8)
	for i, n := range names {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			errs[i] = f(n)
		}()
	}
	wg.Wait()
	var out []error
	for _, e := range errs {
		if e != nil {
			out = append(out, e)
		}
	}
	return out
}

// embeddedBudget is where the audit starts to talk about the size of public/.
const embeddedBudget = 50 << 20

type sizedFile struct {
	name string
	size int64
}

// embeddedFiles lists what of public/ goes into the binary, the biggest first,
// and of those the ones that go out uncompressed because they are too big for
// the app to compress by itself.
func embeddedFiles(root string) (files []sizedFile, total int64, plain []string, err error) {
	folders, err := externalFolders(root)
	if err != nil {
		return nil, 0, nil, err
	}
	public := filepath.Join(root, "public")
	err = filepath.WalkDir(public, func(p string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return err
		}
		rel, err := filepath.Rel(public, p)
		if err != nil {
			return err
		}
		name := "/" + filepath.ToSlash(rel)
		st, err := d.Info()
		if err != nil || isExternal(folders, name) {
			return err
		}
		files = append(files, sizedFile{name, st.Size()})
		total += st.Size()
		switch strings.ToLower(filepath.Ext(name)) {
		case ".glb", ".gltf", ".bin", ".wasm", ".js", ".json", ".css", ".svg":
			_, gz := os.Stat(p + ".gz")
			_, br := os.Stat(p + ".br")
			if st.Size() > 4<<20 && gz != nil && br != nil {
				plain = append(plain, name)
			}
		}
		return nil
	})
	sort.SliceStable(files, func(i, j int) bool { return files[i].size > files[j].size })
	return files, total, plain, err
}
