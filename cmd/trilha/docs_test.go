package main

import (
	"bytes"
	"strings"
	"testing"
)

// trilha docs (spec 195): the index, one page, a search, and the two refusals
// — a slug that names two pages and a topic nothing mentions — without a
// project, a network or a process.
func TestDocsCommand(t *testing.T) {
	docs := func(args ...string) (string, error) {
		var out bytes.Buffer
		err := docsTo(&out, args)
		return out.String(), err
	}
	out, err := docs()
	if err != nil || !strings.Contains(out, version) || !strings.Contains(out, "/reference/mcp") {
		t.Fatalf("index: %v\n%.300s", err, out)
	}
	if out, err := docs("mcp"); err != nil || !strings.HasPrefix(out, "# mcp\n") {
		t.Fatalf("page: %v %.100s", err, out)
	}
	// The language flag goes anywhere, and picks the locale of the slug.
	if out, err := docs("mcp", "--lang", "pt"); err != nil || !strings.Contains(out, "Cliente e servidor") {
		t.Fatalf("pt page: %v %.100s", err, out)
	}
	if out, err := docs("--lang=pt", "mcp"); err != nil || !strings.Contains(out, "Cliente e servidor") {
		t.Fatalf("pt page, flag first: %v %.100s", err, out)
	}
	if out, err := docs("server/discover"); err != nil || !strings.Contains(out, "/reference/mcp") {
		t.Fatalf("search: %v\n%s", err, out)
	}
	if _, err := docs("security"); err == nil || !strings.Contains(err.Error(), "/learn/security") || !strings.Contains(err.Error(), "/reference/security") {
		t.Fatalf("ambiguous: %v", err)
	}
	if _, err := docs("zzzz-nothing-says-this"); err == nil {
		t.Fatal("a topic nothing mentions answered")
	}
	if _, err := docs("--lang", "fr", "mcp"); err == nil {
		t.Fatal("--lang fr accepted")
	}
}
