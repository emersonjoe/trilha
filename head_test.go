package trilha

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/emersonjoe/trilha/h"
)

func headApp(t *testing.T, page PageFunc, layouts ...LayoutFunc) *App {
	t.Helper()
	a := New(Config{Env: Prod, Secret: []byte(strings.Repeat("s", 40)), Logger: quiet(), Public: fstest.MapFS{
		"site.css": {Data: []byte("a")}, "game.css": {Data: []byte("b")}, "area.css": {Data: []byte("c")},
	}})
	root := func(c *Ctx, children h.Node) (h.Node, error) {
		c.Meta("generator", "root")
		return h.Html(h.Lang("en"), h.Head(h.Meta(h.Charset("utf-8")), h.Meta(h.Name("theme-color"), h.Content("#fff")),
			h.Title(h.Text(c.Title())), h.Link(h.Rel("stylesheet"), h.Href(c.Asset("/site.css")))),
			h.Body(h.Class("ui-body"), h.Data("a", "x > y"), h.Header(h.Class("ui-header")), children)), nil
	}
	a.SetRootLayout(root)
	a.Register(Route{Pattern: "/", Page: page, Layouts: append(layouts, root)})
	a.Register(Route{Pattern: "/other", Page: func(c *Ctx) (h.Node, error) { return h.P(h.Text("other")), nil }, Layouts: []LayoutFunc{root}})
	return a
}

// The page writes in the document its root layout renders, in a fixed order
// and once (#347).
func TestPageWritesInTheHead(t *testing.T) {
	area := func(c *Ctx, children h.Node) (h.Node, error) {
		c.Stylesheet("/area.css")
		c.Stylesheet("/site.css") // the root has it
		c.Meta("description", "the area")
		return h.Section(children), nil
	}
	a := headApp(t, func(c *Ctx) (h.Node, error) {
		c.SetTitle("Play")
		c.Stylesheet("/game.css")
		c.Stylesheet("/game.css")
		c.Meta("theme-color", "#000")
		c.Meta("description", `"mine"`)
		c.Canonical("https://example.com/?a=1&b=2")
		c.Head(h.Link(h.Rel("alternate"), h.Href("/feed.xml")), nil)
		c.BodyClass("app-full", "dark")
		c.BodyAttr("data-a", "z")
		c.BodyAttr("data-screen", `a"b`)
		return h.P(h.Text("page")), nil
	}, area)
	body := get(t, a, "GET", "/", "", nil).Body.String()
	want := `<head><meta charset="utf-8"><title>Play</title><link rel="stylesheet" href="` + a.Asset("/site.css") + `">` +
		`<meta name="generator" content="root"><link rel="stylesheet" href="` + a.Asset("/area.css") + `">` +
		`<link rel="stylesheet" href="` + a.Asset("/game.css") + `"><meta name="theme-color" content="#000">` +
		`<meta name="description" content="&#34;mine&#34;"><link rel="canonical" href="https://example.com/?a=1&amp;b=2">` +
		`<link rel="alternate" href="/feed.xml"></head><body class="ui-body app-full dark" data-a="z" data-screen="a&#34;b"><header`
	if !strings.Contains(body, want) {
		t.Errorf("want\n%s\nin\n%s", want, body)
	}
	if other := get(t, a, "GET", "/other", "", nil).Body.String(); strings.Contains(other, "game.css") || strings.Contains(other, "app-full") {
		t.Errorf("it leaked to another page:\n%s", other)
	}
	// In a fragment there is no document to write in, and nothing breaks.
	frag := get(t, a, "GET", "/", "", map[string]string{"Trilha-Fragment": "x"})
	if frag.Body.String() != "<p>page</p>" || frag.Header().Get("Trilha-Reload") != "1" {
		t.Errorf("fragment: %q %v", frag.Body, frag.Header())
	}
}

// What only the layouts add is the same for the whole area: its pages go on
// being swapped, and so does a page that only describes itself.
func TestLayoutHeadDoesNotStopClientNavigation(t *testing.T) {
	a := headApp(t, func(c *Ctx) (h.Node, error) {
		c.Meta("description", "a page")
		c.Canonical("https://example.com/")
		return h.P(), nil
	}, func(c *Ctx, n h.Node) (h.Node, error) { c.Stylesheet("/area.css"); c.BodyClass("area"); return n, nil })
	if rec := get(t, a, "GET", "/", "", nil); rec.Header().Get("Trilha-Reload") != "" || !strings.Contains(rec.Body.String(), "ui-body area") {
		t.Errorf("%v\n%s", rec.Header(), rec.Body)
	}
}

func TestBarePage(t *testing.T) {
	fail := false
	a := headApp(t, func(c *Ctx) (h.Node, error) {
		c.Bare()
		c.SetTitle("Play <now>")
		c.Stylesheet("/game.css")
		c.BodyClass("app-full")
		if fail {
			return nil, errors.New("boom")
		}
		return h.Main(h.Text("whole screen")), nil
	})
	body := get(t, a, "GET", "/", "", nil).Body.String()
	want := `"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Play &lt;now&gt;</title>` +
		`<link rel="stylesheet" href="` + a.Asset("/game.css") + `"></head><body class="app-full"><main>whole screen</main></body></html>`
	if !strings.HasPrefix(body, `<!doctype html><html lang="`) || !strings.HasSuffix(body, want) || strings.Contains(body, "ui-header") {
		t.Errorf("want …%s\ngot %s", want, body)
	}
	if n := strings.Count(get(t, a, "GET", "/other", "", nil).Body.String(), "ui-header"); n != 1 {
		t.Errorf("the page beside it lost its frame")
	}
	// The error page is the site's, with its frame.
	fail = true
	a.SetErrorPage(func(*Ctx, error) (h.Node, error) { return h.P(h.Text("sorry")), nil })
	if rec := get(t, a, "GET", "/", "", nil); rec.Code != 500 || !strings.Contains(rec.Body.String(), "ui-header") || strings.Contains(rec.Body.String(), "app-full") {
		t.Errorf("error page: %d %s", rec.Code, rec.Body)
	}
}

// The declarations of the islands are for the editor, not for the visitor
// (#348).
func TestDeclarationsAreNotServedInProduction(t *testing.T) {
	for env, code := range map[Env]int{Prod: 404, Dev: 200} {
		a := New(Config{Env: env, Secret: []byte(strings.Repeat("s", 40)), Logger: quiet(),
			Public: fstest.MapFS{"islands.d.ts": {Data: []byte("export interface P {}")}, "a.js": {Data: []byte("1")}}})
		if rec := get(t, a, "GET", "/islands.d.ts", "", nil); rec.Code != code {
			t.Errorf("%v: %d, want %d", env, rec.Code, code)
		}
		if rec := get(t, a, "GET", "/a.js", "", nil); rec.Code != 200 {
			t.Errorf("%v: the module: %d", env, rec.Code)
		}
	}
}
