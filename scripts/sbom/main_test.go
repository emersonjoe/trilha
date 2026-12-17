package main

import (
	"encoding/json"
	"strings"
	"testing"
)

const golist = `{"Path":"example.com/app","Main":true}
{"Path":"golang.org/x/sys","Version":"v0.51.0","Sum":"h1:abc=","Indirect":true}
{"Path":"github.com/a/b","Version":"v1.2.3","Sum":"h1:def="}
{"Path":"github.com/c/d","Version":"v1.0.0","Replace":{"Path":"../d","Version":""}}
`

func TestBuildIsCycloneDXWithOneComponentPerModule(t *testing.T) {
	out, err := Build(strings.NewReader(golist), "example.com/app", "v1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	var d struct {
		BOMFormat, SpecVersion, SerialNumber string
		Metadata                             struct{ Component struct{ Name, PURL string } }
		Components                           []struct {
			BOMRef, Name, Version, PURL string
			Properties                  []struct{ Name, Value string }
		}
	}
	if err := json.Unmarshal(out, &d); err != nil {
		t.Fatalf("not JSON: %v", err)
	}
	if d.BOMFormat != "CycloneDX" || d.SpecVersion != "1.5" || !strings.HasPrefix(d.SerialNumber, "urn:uuid:") {
		t.Fatalf("header: %+v", d)
	}
	if d.Metadata.Component.Name != "example.com/app" || d.Metadata.Component.PURL != "pkg:golang/example.com/app@v1.0.0" {
		t.Fatalf("main component: %+v", d.Metadata.Component)
	}
	if len(d.Components) != 3 {
		t.Fatalf("want the 3 non-main modules, got %d", len(d.Components))
	}
	// Sorted, so the file does not churn.
	if d.Components[0].Name != "../d" && d.Components[0].Name != "github.com/a/b" {
		t.Fatalf("not sorted: %+v", d.Components)
	}
	var sawSum, sawReplace bool
	for _, c := range d.Components {
		for _, p := range c.Properties {
			sawSum = sawSum || (c.Name == "github.com/a/b" && p.Name == "go:sum" && p.Value == "h1:def=")
			sawReplace = sawReplace || (p.Name == "go:replaces" && p.Value == "github.com/c/d@v1.0.0")
		}
	}
	if !sawSum || !sawReplace {
		t.Fatalf("sum=%v replace=%v: %s", sawSum, sawReplace, out)
	}
}

func TestBuildIsDeterministic(t *testing.T) {
	a, _ := Build(strings.NewReader(golist), "x", "v1")
	b, _ := Build(strings.NewReader(golist), "x", "v1")
	if string(a) != string(b) {
		t.Fatal("the same graph must give the same bytes")
	}
}

func TestBuildRefusesGarbage(t *testing.T) {
	if _, err := Build(strings.NewReader("not json"), "x", "v1"); err == nil {
		t.Fatal("garbage in must be an error")
	}
}

func TestBuildWithNoDependenciesHasAnEmptyList(t *testing.T) {
	out, err := Build(strings.NewReader(`{"Path":"x","Main":true}`), "x", "v1")
	if err != nil || !strings.Contains(string(out), `"components": []`) {
		t.Fatalf("%v %s", err, out)
	}
}
