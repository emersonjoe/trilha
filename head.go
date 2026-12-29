package trilha

import (
	"bytes"
	"html"
	"regexp"
	"sort"
	"strings"

	"github.com/emersonjoe/trilha/h"
)

// The root layout writes the document, and what a page could tell it was the
// title. A page with a stylesheet, a theme colour or a body class of its own
// had to invent a channel with Set and Get, and one that is a whole screen — a
// game, an editor, a login — could only leave the frame if every other page
// moved to a group (#347).

// headItem is one thing for <head>. depth says who asked: 0 is the page, 1 the
// layout closest to it, and so on out to the root.
type headItem struct {
	key   string // the same key twice is one item, and the page wins
	node  h.Node
	depth int
}

// Head adds nodes to the end of <head>. The root layout does nothing for it.
//
//	c.Head(h.Link(h.Rel("alternate"), h.Type("application/rss+xml"), h.Href("/feed.xml")))
//
// The page and any layout may call it. What the root layout adds comes first,
// then the layouts inside it and last the page, so between two equal CSS rules
// the page's is the one that counts. In a fragment it does nothing, because
// there is no <head>. A script of your own needs trilha.NonceAttr(c).
func (c *Ctx) Head(nodes ...h.Node) {
	c.ownDocument()
	for _, n := range nodes {
		c.addHead("", n)
	}
}

// Stylesheet adds a stylesheet of public/ to this page, with its version:
//
//	c.Stylesheet("/game.css")
//
// The same file asked for twice, or already in the layout, goes out once.
func (c *Ctx) Stylesheet(file string) {
	c.ownDocument()
	href := c.Asset(file)
	c.addHead("css:"+href, h.Link(h.Rel("stylesheet"), h.Href(href)))
}

// Meta sets <meta name content>, in the place of the one with the same name in
// the layout: c.Meta("theme-color", "#0b1020").
func (c *Ctx) Meta(name, content string) {
	name = strings.ToLower(name)
	switch name {
	case "theme-color", "color-scheme", "viewport": // what the open document obeys
		c.ownDocument()
	}
	c.addHead("meta:"+name, h.Meta(h.Name(name), h.Content(content)))
}

// Canonical says which address is the real one of a page that answers at more
// than one. Give the whole URL.
func (c *Ctx) Canonical(url string) {
	c.addHead("canonical", h.Link(h.Rel("canonical"), h.Href(url)))
}

// BodyClass adds classes to <body>, beside those of the layout.
func (c *Ctx) BodyClass(classes ...string) {
	c.bodyClass = append(c.bodyClass, classes...)
	c.ownDocument()
}

// BodyAttr sets an attribute of <body>, in the place of the layout's.
func (c *Ctx) BodyAttr(name, value string) {
	if strings.EqualFold(name, "class") {
		c.BodyClass(value)
		return
	}
	c.bodyAttrs = append(c.bodyAttrs, [2]string{strings.ToLower(name), value})
	c.ownDocument()
}

// Bare sends the page without any layout, root included. A page that returns
// something other than h.Html gets a minimal document around it, with the
// title, the language and what Head, Stylesheet, Meta and BodyClass added:
//
//	func Page(c *trilha.Ctx) (h.Node, error) {
//		c.Bare()
//		c.SetTitle("Play")
//		c.Stylesheet("/game.css")
//		return h.Main(c.Island("/game.js", nil)), nil
//	}
//
// The kit's CSS comes with the root layout, so a bare page that uses it adds
// c.Head(ui.Head(c)). Middleware runs as always: what protects a page is there
// and never in a layout. Call it in the page; in a layout it is too late.
func (c *Ctx) Bare() {
	if c.layoutDepth > 0 {
		c.app.warnOnce("bare:"+c.r.URL.Path, "trilha: Bare called in a layout does nothing; call it in the page", "path", c.r.URL.Path)
		return
	}
	c.bare = true
	c.ownDocument()
}

func (c *Ctx) addHead(key string, n h.Node) {
	if n == nil {
		return
	}
	if key != "" {
		for i := range c.head {
			if c.head[i].key != key {
				continue
			}
			// A stylesheet belongs to the outermost who asked, so the rules
			// of whoever is inside still come after it.
			if strings.HasPrefix(key, "css:") {
				c.head[i].depth = c.layoutDepth
			}
			return
		}
	}
	c.head = append(c.head, headItem{key: key, node: n, depth: c.layoutDepth})
}

// ownDocument marks a page whose <head> or <body> is not the area's. Client
// navigation swaps a region and keeps the document, so such a page loads for
// real, and so does the one after it (see relaxCSP). What a layout adds is the
// same for every page under it and does not count.
func (c *Ctx) ownDocument() {
	if c.layoutDepth == 0 && !c.w.wrote {
		c.w.Header().Set(reloadHeader, "1")
	}
}

// dropDocument forgets what a page asked for before it failed: the error page
// is not that page, and wears the site's layout.
func (c *Ctx) dropDocument() {
	c.head, c.bodyClass, c.bodyAttrs, c.bare = nil, nil, nil, false
}

// applyLayouts wraps the page with its layouts, innermost first.
func (c *Ctx) applyLayouts(layouts []LayoutFunc, node h.Node) (h.Node, error) {
	if c.bare {
		return node, nil
	}
	defer func() { c.layoutDepth = 0 }()
	for i, l := range layouts {
		c.layoutDepth = i + 1
		var err error
		if node, err = l(c, node); err != nil {
			return nil, err
		}
	}
	return node, nil
}

// bareShell is the start of the document of a page without a layout.
func (c *Ctx) bareShell() string {
	return `<!doctype html><html lang="` + html.EscapeString(c.Locale()) + `"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width, initial-scale=1"><title>` + html.EscapeString(c.Title()) + `</title></head><body>`
}

// ownsDocument says whether writeHTML has something to put in the document.
func (c *Ctx) ownsDocument() bool {
	return len(c.head) > 0 || len(c.bodyClass) > 0 || len(c.bodyAttrs) > 0
}

var classAttr = regexp.MustCompile(`(?i)(\sclass=")([^"]*)(")`)

// injectDocument writes what the page asked for into the document the layout
// rendered. It works on the bytes because a layout may be templ or
// html/template and not a tree of h nodes.
func (c *Ctx) injectDocument(doc []byte) ([]byte, error) {
	lower := bytes.ToLower(doc)
	start := bytes.Index(lower, []byte("<head"))
	end := -1
	if start >= 0 {
		end = bytes.Index(lower[start:], []byte("</head"))
	}
	if end < 0 {
		if len(c.head) > 0 {
			c.app.warnOnce("no-head:"+c.r.URL.Path, "trilha: the document has no <head>…</head>, so what the page added to it is lost", "path", c.r.URL.Path)
		}
		return doc, nil
	}
	end += start
	head := doc[start:end]

	items := append([]headItem(nil), c.head...)
	sort.SliceStable(items, func(i, j int) bool { return items[i].depth > items[j].depth })
	var add bytes.Buffer
	for _, it := range items {
		var one bytes.Buffer
		if err := it.node.Render(&one); err != nil {
			return nil, err
		}
		switch {
		case strings.HasPrefix(it.key, "css:"):
			if bytes.Contains(head, []byte(`href="`+html.EscapeString(strings.TrimPrefix(it.key, "css:"))+`"`)) {
				continue
			}
		case strings.HasPrefix(it.key, "meta:"):
			head = dropTag(head, "meta", "name", strings.TrimPrefix(it.key, "meta:"))
		case it.key == "canonical":
			head = dropTag(head, "link", "rel", "canonical")
		}
		add.Write(one.Bytes())
	}

	rest := doc[end:]
	lowRest := lower[end:]
	var body []byte
	if len(c.bodyClass)+len(c.bodyAttrs) > 0 {
		if i := bytes.Index(lowRest, []byte("<body")); i >= 0 {
			if j := bytes.IndexByte(rest[i:], '>'); j >= 0 {
				body = append(body, rest[:i]...)
				body = append(body, c.bodyTag(string(rest[i:i+j+1]))...)
				rest = rest[i+j+1:]
			}
		}
	}
	out := make([]byte, 0, len(doc)+add.Len()+128)
	out = append(out, doc[:start]...)
	out = append(out, head...)
	out = append(out, add.Bytes()...)
	out = append(out, body...)
	return append(out, rest...), nil
}

// bodyTag is the layout's <body …> with the page's classes and attributes.
func (c *Ctx) bodyTag(tag string) string {
	attrs := strings.TrimSuffix(tag[len("<body"):], ">")
	if len(c.bodyClass) > 0 {
		add := html.EscapeString(strings.Join(c.bodyClass, " "))
		if m := classAttr.FindStringSubmatchIndex(attrs); m != nil {
			attrs = attrs[:m[5]] + " " + add + attrs[m[5]:]
		} else {
			attrs += ` class="` + add + `"`
		}
	}
	for _, a := range c.bodyAttrs {
		attrs = attrRegexp(a[0]).ReplaceAllString(attrs, "$1")
		s, err := h.Render(h.Attr(a[0], a[1]))
		if err != nil {
			continue
		}
		attrs += s
	}
	return "<body" + attrs + ">"
}

func attrRegexp(name string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)\s` + regexp.QuoteMeta(name) + `(?:="[^"]*"|(\s|$))`)
}

// dropTag removes from head the void elements with that attribute.
func dropTag(head []byte, tag, attr, value string) []byte {
	re := regexp.MustCompile(`(?i)<` + tag + `\b[^>]*\s` + attr + `="` + regexp.QuoteMeta(html.EscapeString(value)) + `"[^>]*>`)
	return re.ReplaceAllLiteral(head, nil)
}
