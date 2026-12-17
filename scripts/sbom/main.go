// Command sbom turns `go list -m -json all` into a CycloneDX 1.5 JSON document.
//
//	go list -m -json all | go run ./scripts/sbom -name trilha -version v0.168.0 > trilha.cdx.json
//
// It exists so the release can attach a software bill of materials without a
// new dependency: the standard library reads what the go command already knows.
// The output is deterministic (no timestamp, the serial number is a hash of the
// content), so the same module graph always produces the same bytes.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
)

// module is the part of `go list -m -json` this program reads.
type module struct {
	Path     string
	Version  string
	Main     bool
	Indirect bool
	Sum      string
	Replace  *module
}

type property struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type component struct {
	Type       string     `json:"type"`
	BOMRef     string     `json:"bom-ref"`
	Name       string     `json:"name"`
	Version    string     `json:"version,omitempty"`
	PURL       string     `json:"purl,omitempty"`
	Properties []property `json:"properties,omitempty"`
}

type bom struct {
	BOMFormat    string      `json:"bomFormat"`
	SpecVersion  string      `json:"specVersion"`
	SerialNumber string      `json:"serialNumber"`
	Version      int         `json:"version"`
	Metadata     metadata    `json:"metadata"`
	Components   []component `json:"components"`
}

type metadata struct {
	Component component `json:"component"`
}

func purl(path, version string) string {
	if version == "" {
		return "pkg:golang/" + path
	}
	return "pkg:golang/" + path + "@" + version
}

// Build reads the concatenated JSON objects `go list -m -json all` writes and
// returns the SBOM. name and version describe the module the list was taken in
// when `go list` does not (a module with no version, as in a checkout).
func Build(r io.Reader, name, version string) ([]byte, error) {
	dec := json.NewDecoder(r)
	doc := bom{BOMFormat: "CycloneDX", SpecVersion: "1.5", Version: 1}
	doc.Metadata.Component = component{Type: "application", BOMRef: name, Name: name, Version: version, PURL: purl(name, version)}
	for {
		var m module
		if err := dec.Decode(&m); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("sbom: reading go list output: %w", err)
		}
		if m.Main {
			doc.Metadata.Component.Name = m.Path
			doc.Metadata.Component.BOMRef = m.Path
			doc.Metadata.Component.PURL = purl(m.Path, version)
			continue
		}
		// A replaced module is what is actually built.
		used := m
		if m.Replace != nil {
			used = *m.Replace
		}
		c := component{
			Type: "library", BOMRef: purl(used.Path, used.Version), Name: used.Path,
			Version: used.Version, PURL: purl(used.Path, used.Version),
		}
		if used.Sum != "" {
			c.Properties = append(c.Properties, property{"go:sum", used.Sum})
		}
		if m.Indirect {
			c.Properties = append(c.Properties, property{"go:indirect", "true"})
		}
		if m.Replace != nil {
			c.Properties = append(c.Properties, property{"go:replaces", m.Path + "@" + m.Version})
		}
		doc.Components = append(doc.Components, c)
	}
	sort.Slice(doc.Components, func(i, j int) bool { return doc.Components[i].BOMRef < doc.Components[j].BOMRef })
	if doc.Components == nil {
		doc.Components = []component{}
	}
	body, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(body)
	doc.SerialNumber = fmt.Sprintf("urn:uuid:%x-%x-%x-%x-%x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
	return json.MarshalIndent(doc, "", "  ")
}

func main() {
	name := flag.String("name", "", "module path of the described module when go list marks none as main")
	version := flag.String("version", "", "version of the described module, such as v0.168.0")
	flag.Parse()
	out, err := Build(os.Stdin, *name, *version)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}
