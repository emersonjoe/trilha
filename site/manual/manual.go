// Package manual is the documentation of this version of Trilha, embedded in
// the binary that imports it: the same Markdown pages the site serves, in
// English and Portuguese, read without network. `trilha docs` prints them and
// the MCP servers of the CLI (`trilha mcp`, the one `trilha dev` mounts)
// answer from them, so an agent reads the documentation of the framework it
// is actually compiling against, not of whatever the site says today.
//
// It lives under site/ because the pages do (site/internal/docs); this
// package is the one door from outside the site to them.
package manual

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/emersonjoe/trilha/ai"
	"github.com/emersonjoe/trilha/site/internal/docs"
)

// Page is one documentation page.
type Page struct {
	Locale      string `json:"locale"` // "en" or "pt"
	Path        string `json:"path"`   // the site path: /reference/mcp, /pt/referencia/mcp
	Section     string `json:"section"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Body        string `json:"-"` // Markdown, without the front matter
}

// Markdown is the page as one document: title, description and body.
func (p Page) Markdown() string {
	return "# " + p.Title + "\n\n" + p.Description + "\n\n" + strings.TrimSpace(p.Body) + "\n"
}

func from(p docs.Page) Page {
	return Page{Locale: p.Locale, Path: p.Path(), Section: p.Section, Title: p.Title, Description: p.Description, Body: p.Body}
}

// Locale normalizes a language: "pt" (or anything starting with it) is
// Portuguese, the rest English.
func Locale(l string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(l)), "pt") {
		return "pt"
	}
	return "en"
}

// Pages lists the pages of one locale in navigation order.
func Pages(locale string) []Page {
	var out []Page
	for _, p := range docs.Pages(Locale(locale)) {
		out = append(out, from(p))
	}
	return out
}

// Find resolves a topic to one page of the locale. The topic is a site path
// ("/reference/mcp", "reference/mcp", "/pt/referencia/mcp" — any locale's
// path is accepted as given) or a page slug ("mcp", "pagination"). When a
// slug names more than one page, page is empty and candidates lists them; when
// nothing matches, both are empty.
func Find(topic, locale string) (page Page, candidates []Page) {
	topic = strings.Trim(strings.TrimSpace(topic), "/")
	if topic == "" {
		return Page{}, nil
	}
	for _, p := range docs.All() {
		if strings.Trim(p.Path(), "/") == topic {
			return from(p), nil
		}
	}
	for _, p := range docs.Pages(Locale(locale)) {
		if p.Slug == topic || (p.Slug == "" && p.Section == topic) {
			candidates = append(candidates, from(p))
		}
	}
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	return Page{}, candidates
}

// Hit is one search result.
type Hit struct {
	Path        string `json:"path"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Search answers the pages of the locale whose title, description or body
// hold every word of the query (case ignored); pages that hold them in the
// title come first. limit caps the answer (1 to 50; 10 when out of range).
func Search(query, locale string, limit int) []Hit {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return nil
	}
	if limit < 1 || limit > 50 {
		limit = 10
	}
	type scored struct {
		hit   Hit
		score int
		order int
	}
	var all []scored
	for i, p := range docs.Pages(Locale(locale)) {
		title := strings.ToLower(p.Title)
		hay := title + "\n" + strings.ToLower(p.Description) + "\n" + strings.ToLower(p.Body)
		score, ok := 0, true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				ok = false
				break
			}
			if strings.Contains(title, w) {
				score++
			}
		}
		if ok {
			all = append(all, scored{Hit{p.Path(), p.Title, p.Description}, score, i})
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].score > all[j].score })
	var out []Hit
	for _, s := range all {
		if len(out) == limit {
			break
		}
		out = append(out, s.hit)
	}
	return out
}

// Tools are the two read-only MCP tools over these pages, with the names the
// site's documentation server uses: search_docs and get_page. version goes in
// the descriptions, so the model knows which release the answers describe.
func Tools(version string) []*ai.Tool {
	return []*ai.Tool{
		ai.NewTool("search_docs",
			"Search the documentation of Trilha "+version+" (the version installed here, embedded in this binary) by title, description and body. Answers paths for get_page.",
			ai.Schema(`{"type":"object","properties":{"query":{"type":"string","minLength":1},"locale":{"type":"string","enum":["en","pt"]},"limit":{"type":"integer","minimum":1,"maximum":50}},"required":["query"]}`),
			ai.Typed(func(_ context.Context, in struct {
				Query  string `json:"query"`
				Locale string `json:"locale"`
				Limit  int    `json:"limit"`
			}) (string, error) {
				if strings.TrimSpace(in.Query) == "" {
					return "", errors.New("query is required")
				}
				hits := Search(in.Query, in.Locale, in.Limit)
				if hits == nil {
					hits = []Hit{}
				}
				b, err := json.MarshalIndent(hits, "", "  ")
				return string(b), err
			})),
		ai.NewTool("get_page",
			"Return one page of the Trilha "+version+" documentation as Markdown, by site path (\"/reference/mcp\") or page slug (\"mcp\").",
			ai.Schema(`{"type":"object","properties":{"path":{"type":"string","minLength":1},"locale":{"type":"string","enum":["en","pt"]}},"required":["path"]}`),
			ai.Typed(func(_ context.Context, in struct {
				Path   string `json:"path"`
				Locale string `json:"locale"`
			}) (string, error) {
				p, cands := Find(in.Path, in.Locale)
				if p.Path != "" {
					return p.Markdown(), nil
				}
				if len(cands) > 0 {
					paths := make([]string, len(cands))
					for i, c := range cands {
						paths[i] = c.Path
					}
					return "", fmt.Errorf("%q names more than one page: %s", in.Path, strings.Join(paths, ", "))
				}
				return "", fmt.Errorf("documentation page not found: %s (search_docs finds paths)", in.Path)
			})),
	}
}
