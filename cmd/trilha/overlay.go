package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// binaryOverlay tells go build to compile as if some files of public/ were not
// there, so they stay out of the binary without moving on disk. It only takes
// away: with Go 1.22 an overlay does not add or change a file of an embed. "" is no
// overlay; the caller removes the file it names.
func binaryOverlay(root string) (string, error) {
	external, err := externalFolders(root)
	if err != nil {
		return "", err
	}
	replace := map[string]string{}
	kept := 0
	public := filepath.Join(root, "public")
	err = filepath.WalkDir(public, func(p string, d fs.DirEntry, err error) error {
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(public, p)
		if err != nil {
			return err
		}
		if strings.HasSuffix(p, ".d.ts") || // not served in production (#348)
			isExternal(external, "/"+filepath.ToSlash(rel)) { // too big to carry (#346)
			replace[p] = ""
		} else if !strings.HasPrefix(d.Name(), ".") && !strings.HasPrefix(d.Name(), "_") {
			kept++
		}
		return nil
	})
	if err != nil || len(replace) == 0 || kept == 0 { // an embed of nothing does not compile
		return "", err
	}
	raw, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp("", "trilha-overlay-*.json")
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, err = f.Write(raw)
	return f.Name(), err
}
