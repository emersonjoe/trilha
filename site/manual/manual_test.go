package manual

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// Every page of the site is here, in both locales and in navigation order:
// the binary carries the whole documentation, not a selection that ages.
func TestEveryPageIsEmbedded(t *testing.T) {
	en, pt := Pages("en"), Pages("pt")
	if len(en) == 0 || len(en) != len(pt) {
		t.Fatalf("en %d pages, pt %d", len(en), len(pt))
	}
	if en[0].Path != "/learn" || pt[0].Path != "/pt/aprender" {
		t.Fatalf("first pages: %s, %s", en[0].Path, pt[0].Path)
	}
	for _, p := range append(en, pt...) {
		if p.Title == "" || strings.TrimSpace(p.Body) == "" {
			t.Errorf("%s: empty title or body", p.Path)
		}
	}
}

func TestFind(t *testing.T) {
	for _, c := range []struct{ topic, locale, want string }{
		{"/reference/mcp", "en", "/reference/mcp"},
		{"reference/mcp", "en", "/reference/mcp"},
		{"/pt/referencia/mcp", "en", "/pt/referencia/mcp"}, // a path is taken as given
		{"mcp", "en", "/reference/mcp"},
		{"mcp", "pt", "/pt/referencia/mcp"},
		{"pagination", "en", "/cookbook/pagination"},
		{"reference", "en", "/reference"},
	} {
		p, cands := Find(c.topic, c.locale)
		if p.Path != c.want || cands != nil {
			t.Errorf("Find(%q, %s) = %q %v, want %q", c.topic, c.locale, p.Path, cands, c.want)
		}
	}
	// "security" is a chapter of Learn and a page of the Reference: the
	// answer is the list, never a guess.
	p, cands := Find("security", "en")
	if p.Path != "" || len(cands) != 2 {
		t.Fatalf("ambiguous slug: %q %v", p.Path, cands)
	}
	for _, topic := range []string{"", "nope-nope", "../../etc/passwd"} {
		if p, cands := Find(topic, "en"); p.Path != "" || len(cands) != 0 {
			t.Errorf("Find(%q) = %q %v", topic, p.Path, cands)
		}
	}
}

func TestSearch(t *testing.T) {
	hits := Search("Streamable HTTP", "en", 5)
	if len(hits) == 0 || len(hits) > 5 {
		t.Fatalf("hits = %v", hits)
	}
	found := false
	for _, h := range hits {
		found = found || h.Path == "/reference/mcp"
	}
	if !found {
		t.Errorf("/reference/mcp not among %v", hits)
	}
	if got := Search("   ", "en", 5); got != nil {
		t.Errorf("empty query answered %v", got)
	}
	if got := Search("zzzz-no-page-says-this", "en", 5); got != nil {
		t.Errorf("answered %v", got)
	}
}

// The MCP tools answer what Find and Search answer; the page as the tool
// returns it is the page as `trilha docs` prints it.
func TestTools(t *testing.T) {
	tools := Tools("9.9.9")
	if len(tools) != 2 || tools[0].Name != "search_docs" || tools[1].Name != "get_page" {
		t.Fatalf("tools: %v", tools)
	}
	if !strings.Contains(tools[0].Description, "9.9.9") {
		t.Errorf("the version is not in the description: %s", tools[0].Description)
	}
	out, err := tools[1].Func(context.Background(), json.RawMessage(`{"path":"/reference/mcp"}`))
	want, _ := Find("/reference/mcp", "en")
	if err != nil || out != want.Markdown() {
		t.Fatalf("get_page: %v", err)
	}
	if _, err := tools[1].Func(context.Background(), json.RawMessage(`{"path":"security"}`)); err == nil || !strings.Contains(err.Error(), "/learn/security") {
		t.Errorf("ambiguous get_page: %v", err)
	}
	out, err = tools[0].Func(context.Background(), json.RawMessage(`{"query":"server/discover"}`))
	if err != nil || !strings.Contains(out, "/reference/mcp") {
		t.Fatalf("search_docs: %v %s", err, out)
	}
}
