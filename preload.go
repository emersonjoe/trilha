package trilha

import (
	"bytes"
	"html"
	"net/http"
	"path"
	"strings"
)

// PreloadOption tunes Ctx.Preload.
type PreloadOption string

// The fetch priority of a preload. High is for the one thing the first screen
// waits for: with everything high, nothing is.
const (
	PriorityHigh PreloadOption = "high"
	PriorityLow  PreloadOption = "low"
)

type preload struct{ href, as, priority string }

// maxPreloads is where the dev server starts to complain: past it the preloads
// compete with what the page needs to show up.
const maxPreloads = 8

// Preload tells the browser to fetch a static file now, before the code that
// needs it runs:
//
//	c.Preload("/models/hero.glb", "fetch")
//	c.Preload("/hero.avif", "image", trilha.PriorityHigh)
//
// as is what will ask for it: "fetch" (fetch, XMLHttpRequest and the loaders
// built on them, three.js included), "image", "font", "style" or "script".
// Sound and video have no preload in the browsers; use "fetch" when the code
// fetches them. The address is the versioned one that Asset and island.asset
// give, and the file is downloaded twice if the code asks for another.
//
// Safari does not give a "fetch" preload to the code that asks: it comes from
// the cache if it is done by then, and is downloaded twice if it is not. So
// preload the small file that names the others, and let the island ask for the
// big one as the first thing it does.
//
// It goes out in <head> and in the Link header. The module of an island is
// preloaded without asking; see Ctx.Island.
func (c *Ctx) Preload(file, as string, opts ...PreloadOption) {
	switch as {
	case "fetch", "image", "font", "style", "script":
	default:
		c.app.warnOnce("preload:"+as, "trilha: Preload ignored: no browser preloads this kind",
			"as", as, "file", file, "kinds", "fetch, image, font, style, script")
		return
	}
	p := preload{href: c.Asset(file), as: as}
	for _, o := range opts {
		p.priority = string(o)
	}
	for _, old := range c.preloads {
		if old.href == p.href {
			return
		}
	}
	c.preloads = append(c.preloads, p)
	if len(c.preloads) == maxPreloads+1 && c.app.cfg.Env == Dev {
		c.app.warnOnce("preload-many:"+c.r.URL.Path, "trilha: this page preloads too much; what it needs first now waits in line with the rest",
			"path", c.r.URL.Path, "limit", maxPreloads)
	}
}

// link is the value of a Link header.
func (p preload) link() string {
	s := "<" + strings.NewReplacer("<", "%3C", ">", "%3E", "\r", "", "\n", "").Replace(p.href) + ">; rel=preload; as=" + p.as
	if p.cors() {
		s += "; crossorigin"
	}
	if p.priority != "" {
		s += "; fetchpriority=" + p.priority
	}
	return s
}

// cors: a preload of these two is only matched to the request when both are in
// CORS mode, on the same origin too.
func (p preload) cors() bool { return p.as == "fetch" || p.as == "font" }

func (p preload) element() string {
	s := `<link rel="preload" href="` + html.EscapeString(p.href) + `" as="` + p.as + `"`
	if p.cors() {
		s += ` crossorigin`
	}
	if p.priority != "" {
		s += ` fetchpriority="` + p.priority + `"`
	}
	return s + ">"
}

// EarlyHints sends what Preload has declared so far in a 103 response, before
// the real one. Call it between the preloads and the slow part of the page:
//
//	c.Preload("/models/hero.glb", "fetch")
//	c.EarlyHints()
//	match, err := db.Match(c.Context(), id)
//
// It does nothing on HTTP/1.x, where an old client takes a 103 for the answer.
// Behind a proxy the app usually speaks HTTP/1.1 and so sends none: there, the
// Link header of the final response is what a CDN learns the hints from.
func (c *Ctx) EarlyHints() {
	if len(c.preloads) == 0 || c.w.wrote || c.r.ProtoMajor < 2 {
		return
	}
	// A 1xx carries the header map as it is, and the map already has cookies
	// and cache rules that belong to the final answer. Only the links go, and
	// the policy the browser has to judge them by.
	hdr := c.w.Header()
	saved := hdr.Clone()
	for k := range hdr {
		delete(hdr, k)
	}
	for _, p := range c.preloads {
		hdr.Add("Link", p.link())
	}
	if csp := saved.Get("Content-Security-Policy"); csp != "" {
		hdr.Set("Content-Security-Policy", csp)
	}
	c.w.ResponseWriter.WriteHeader(http.StatusEarlyHints)
	for k := range hdr {
		delete(hdr, k)
	}
	for k, v := range saved {
		hdr[k] = v
	}
}

// modulePreloads are the modules an island needs before it can run: its own
// and what it imports statically. What sits behind an import() stays where the
// code put it.
func (a *App) modulePreloads(srcs []string) []string {
	var out []string
	seen := map[string]bool{}
	queue := []string{}
	for _, s := range srcs {
		queue = append(queue, path.Clean("/"+strings.SplitN(s, "?", 2)[0]))
	}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if seen[p] || a.assetVersion(strings.TrimPrefix(p, "/")) == "" {
			continue
		}
		seen[p] = true
		out = append(out, a.Asset(p))
		for _, d := range a.moduleImports(p) {
			if !d.lazy && !strings.Contains(d.path, "://") {
				queue = append(queue, d.path)
			}
		}
	}
	return out
}

// headTags is what the framework writes at the top of <head>. The import map
// comes first: a browser ignores a map that arrives after the first module
// started loading, and a modulepreload starts one. For the same reason the
// module preloads never go in the Link header.
func (c *Ctx) headTags() string {
	var b strings.Builder
	if len(c.islandSrcs) > 0 {
		b.WriteString(importMapTag(c.app.importMap(c.islandSrcs), c.Nonce()))
		for _, href := range c.app.modulePreloads(c.islandEager) {
			b.WriteString(`<link rel="modulepreload" href="` + html.EscapeString(href) + `" nonce="` + c.Nonce() + `">`)
		}
	}
	for _, p := range c.preloads {
		b.WriteString(p.element())
	}
	return b.String()
}

// injectHead writes tags as the first thing in <head>.
func injectHead(out []byte, tags string) []byte {
	if tags == "" {
		return out
	}
	i := bytes.Index(bytes.ToLower(out), []byte("<head"))
	if i < 0 {
		return out
	}
	end := bytes.IndexByte(out[i:], '>')
	if end < 0 {
		return out
	}
	at := i + end + 1
	res := make([]byte, 0, len(out)+len(tags))
	res = append(res, out[:at]...)
	res = append(res, tags...)
	return append(res, out[at:]...)
}
