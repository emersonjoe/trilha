package trilha

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/emersonjoe/trilha/h"
)

const (
	// fragmentHeader is the request header naming the wanted part of the page.
	fragmentHeader = "Trilha-Fragment"
	// locationHeader tells the client to navigate for real; a fragment
	// response cannot redirect, or the destination page would be pasted
	// inside a <div>.
	locationHeader = "Trilha-Location"
	// flashHeader carries the messages of a fragment response, which has no
	// redirect for a cookie to survive.
	flashHeader = "Trilha-Flash"
	// followHeader is sent by the kit when it can follow a Trilha-Location in
	// place — swap the destination in instead of reloading (#291).
	followHeader = "Trilha-Follow"
	// islandHeader marks a request island.post or island.get sent: like a
	// fragment, it cannot follow a redirect inside the fetch (#302).
	islandHeader = "Trilha-Island"
	// reloadHeader goes with Trilha-Location when the destination must load
	// for real: the frame around the region changed (RedirectReload).
	reloadHeader = "Trilha-Reload"
	// pushURLHeader and replaceURLHeader say which address rebuilds the state
	// a fragment answer drew (#293).
	pushURLHeader    = "Trilha-Push-Url"
	replaceURLHeader = "Trilha-Replace-Url"
)

// renderPage runs Page, wraps the result with the route's layouts (innermost
// first) and writes the document.
func (a *App) renderPage(c *Ctx, r *Route) error {
	node, err := r.Page(c)
	if err != nil {
		return err
	}
	if node == nil {
		// The page wrote the response itself (or nothing: wrap answers 204).
		return nil
	}
	if c.Fragment() == "" {
		if node, err = c.applyLayouts(r.Layouts, node); err != nil {
			return err
		}
	}
	code := c.status
	if code == 0 {
		code = http.StatusOK
	}
	return a.writeHTML(c, code, node)
}

// Render writes node as a page with the route's layouts applied (innermost
// first), like GET does. Use it in POST handlers to answer a form with
// validation errors inside the same layouts:
//
//	if errs := validate(in); errs.Any() {
//		return c.Render(422, formulario(c, in, errs))
//	}
func (c *Ctx) Render(code int, node h.Node) error {
	if c.route != nil && c.Fragment() == "" {
		var err error
		if node, err = c.applyLayouts(c.route.Layouts, node); err != nil {
			return err
		}
	}
	return c.app.writeHTML(c, code, node)
}

// htmlBufs keeps the render buffers between requests: a page grew a fresh
// one by doubling every time, and that was most of what a request allocated.
var htmlBufs = sync.Pool{New: func() any { return new(bytes.Buffer) }}

// maxPooledBuf is the biggest buffer that goes back to the pool; one huge
// page must not keep its memory for the life of the process.
const maxPooledBuf = 1 << 20

const (
	docOpen    = "<!doctype html>"
	shellOpen  = `<!doctype html><html><head><meta charset="utf-8"></head><body>`
	shellClose = "</body></html>"
)

// writeHTML renders a node to a buffer (so a render error still yields a
// clean 500), prepends the doctype when missing and injects the dev script.
func (a *App) writeHTML(c *Ctx, code int, node h.Node) error {
	if c.w.wrote {
		// The handler already answered (http.NotFound, c.Text...): never
		// append a second document on top of it.
		return nil
	}
	buf := htmlBufs.Get().(*bytes.Buffer)
	buf.Reset()
	defer func() {
		if buf.Cap() <= maxPooledBuf {
			htmlBufs.Put(buf)
		}
	}()
	if node != nil {
		if err := node.Render(buf); err != nil {
			return fmt.Errorf("render: %w", err)
		}
	}
	out := buf.Bytes()
	addVary(c.w.Header(), fragmentHeader)
	if c.Fragment() != "" {
		// A piece of a page: no envelope, no dev script (it would be added
		// again on every swap).
		c.w.Header().Set("Content-Type", "text/html; charset=utf-8")
		c.w.WriteHeader(code)
		_, err := c.w.Write(out)
		return err
	}
	// The envelope goes around the document as separate writes: prepending
	// it would copy the whole page once more.
	head, tail := "", ""
	trimmed := bytes.TrimLeft(out, " \t\r\n")
	if !hasPrefixFold(trimmed, "<!doctype") {
		if hasPrefixFold(trimmed, "<html") {
			head = docOpen
		} else {
			head, tail = shellOpen, shellClose
			if c.bare {
				head = c.bareShell()
			}
		}
	}
	tags := c.headTags()
	for _, p := range c.preloads {
		c.w.Header().Add("Link", p.link())
	}
	dev := a.cfg.Env == Dev && a.cfg.DevReload != Off
	if tags != "" || dev || c.ownsDocument() {
		// Injection looks for </head> and </body> in the whole document, so
		// it needs it in one piece; only these responses pay the copy.
		doc := make([]byte, 0, len(head)+len(out)+len(tail))
		doc = append(append(append(doc, head...), out...), tail...)
		if c.ownsDocument() {
			var err error
			if doc, err = c.injectDocument(doc); err != nil {
				return fmt.Errorf("render head: %w", err)
			}
		}
		doc = injectHead(doc, tags)
		if dev {
			doc = injectDevScript(doc, c.Nonce())
		}
		head, out, tail = "", doc, ""
	}
	c.w.Header().Set("Content-Type", "text/html; charset=utf-8")
	c.w.WriteHeader(code)
	if head != "" {
		if _, err := io.WriteString(c.w, head); err != nil {
			return err
		}
	}
	if _, err := c.w.Write(out); err != nil {
		return err
	}
	if tail != "" {
		_, err := io.WriteString(c.w, tail)
		return err
	}
	return nil
}

func hasPrefixFold(b []byte, prefix string) bool {
	return len(b) >= len(prefix) && strings.EqualFold(string(b[:len(prefix)]), prefix)
}

// wrapRoot applies the root layout, if any, to a framework-provided page.
func (a *App) wrapRoot(c *Ctx, node h.Node) (h.Node, error) {
	if a.rootLayout == nil {
		return node, nil
	}
	return a.rootLayout(c, node)
}

// handleError turns a handler error into a response.
func (a *App) handleError(c *Ctx, err error) {
	if err == nil {
		return
	}
	var re *RedirectError
	if errors.As(err, &re) {
		switch {
		case c.w.wrote:
		case c.Fragment() != "" || c.r.Header.Get(islandHeader) == "1":
			// The browser must navigate: following the redirect inside the
			// fetch would render the destination page as a fragment — or
			// hand an island the destination's HTML as its answer.
			c.w.Header().Set(locationHeader, re.URL)
			if re.Reload {
				c.w.Header().Set(reloadHeader, "1")
			}
			c.w.WriteHeader(http.StatusNoContent)
		default:
			http.Redirect(c.w, c.r, re.URL, re.Code)
		}
		return
	}
	code := statusOf(err)
	if _, isPanic := err.(*panicError); isPanic {
		a.securityEvent(c, "panic", code)
	} else if k := kindForStatus(code); k != "" {
		a.securityEvent(c, k, code)
	}
	if c.w.wrote {
		// Response already started: nothing sensible to send.
		if code >= 500 {
			a.log.Error("handler error after write", "err", err, "path", c.r.URL.Path, "request_id", c.requestID)
		}
		return
	}
	if code >= 500 {
		a.log.Error("handler error", "err", err, "path", c.r.URL.Path, "request_id", c.requestID)
	}
	if c.kind == kindAPI {
		c.writeProblem(a.problemFor(c, err, code))
		return
	}
	if code == http.StatusNotFound {
		a.renderNotFound(c)
		return
	}
	a.renderErrorPage(c, err, code)
}

func (a *App) renderNotFound(c *Ctx) {
	c.dropDocument()
	c.status = http.StatusNotFound
	if a.notFound != nil {
		node, err := a.notFound(c)
		if err == nil && node == nil {
			if c.w.wrote {
				return // the page answered by itself (any status/content type)
			}
			err = errors.New("not_found.go returned nil without writing a response")
		}
		if err == nil {
			node, err = a.wrapRoot(c, node)
		}
		if err == nil {
			if werr := a.writeHTML(c, http.StatusNotFound, node); werr == nil {
				return
			}
		}
		a.log.Error("not_found page failed", "err", err)
	}
	_ = a.writeHTML(c, http.StatusNotFound, simplePage("404 Not Found", "Page not found.", c.r.URL.Path))
}

// renderErrorPage answers with app/error.go for every status that is not 404 —
// a 403 in an app with roles deserves the app's menu and wording as much as a
// 500 does. The framework's own page stays as the net, for an app without
// error.go and for an error.go that itself fails.
func (a *App) renderErrorPage(c *Ctx, cause error, code int) {
	c.status = code
	c.dropDocument()
	if a.errorPage != nil {
		node, err := a.errorPage(c, cause)
		if err == nil && node == nil {
			if c.w.wrote {
				return
			}
			err = errors.New("error.go returned nil without writing a response")
		}
		if err == nil {
			node, err = a.wrapRoot(c, node)
		}
		if err == nil {
			if werr := a.writeHTML(c, code, node); werr == nil {
				return
			}
		}
		a.log.Error("error page failed", "err", err, "status", code)
	}
	title := fmt.Sprintf("%d %s", code, http.StatusText(code))
	if code >= 500 {
		detail := ""
		if a.cfg.Env == Dev {
			detail = hintDetail(cause) + cause.Error()
			if st, ok := cause.(interface{ Stack() string }); ok {
				detail += "\n\n" + st.Stack()
			}
		}
		_ = a.writeHTML(c, code, simplePage(title, "Something went wrong.", detail))
		return
	}
	msg := http.StatusText(code)
	var he *HTTPError
	if errors.As(cause, &he) && he.Message != "" {
		msg = he.Message
	}
	_ = a.writeHTML(c, code, simplePage(title, msg, ""))
}

// simplePage is the framework's fallback page for 404/500.
func simplePage(title, msg, detail string) h.Node {
	return h.Html(h.Lang("pt-BR"),
		h.Head(h.Meta(h.Charset("utf-8")), h.Title(h.Text(title)),
			h.Style(h.Raw("body{font:16px/1.5 system-ui,sans-serif;max-width:48rem;margin:4rem auto;padding:0 1rem;color:#222}pre{background:#f4f4f4;padding:1rem;overflow:auto;white-space:pre-wrap}"))),
		h.Body(h.H1(h.Text(title)), h.P(h.Text(msg)),
			h.If(detail != "", h.Pre(h.Text(detail))),
			h.P(h.Small(h.Text("trilha")))))
}

// panicError wraps a recovered panic with its stack.
type panicError struct {
	value any
	stack string
}

func (p *panicError) Error() string { return fmt.Sprintf("panic: %v", p.value) }
func (p *panicError) Stack() string { return p.stack }

// devScript reconnects to the dev events endpoint and reloads on demand. It
// also leaves window.__trilha.report behind: the kit's script uses it to tell
// the terminal what only the browser can see — a fragment that came back as a
// whole page. It exists in dev and nowhere else, which is what keeps that
// reporting out of production without a flag anybody has to set.
const devScript = `<script{nonce}>(function(){var d=false;function c(){var e=new EventSource('/_trilha/events');e.onmessage=function(m){if(m.data==='reload'){location.reload()}};e.onopen=function(){if(d){location.reload()}};e.onerror=function(){d=true;e.close();setTimeout(c,300)}}c();window.__trilha={report:function(k,v){try{v=v||{};v.kind=k;fetch('/_trilha/report',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(v),keepalive:true})}catch(e){}}}})();</script>`

func injectDevScript(out []byte, nonce string) []byte {
	if bytes.Contains(out, []byte("/_trilha/events")) {
		return out
	}
	script := strings.ReplaceAll(devScript, "{nonce}", ` nonce="`+nonce+`"`)
	i := bytes.LastIndex(bytes.ToLower(out), []byte("</body>"))
	if i < 0 {
		return append(out, []byte(script)...)
	}
	res := make([]byte, 0, len(out)+len(script))
	res = append(res, out[:i]...)
	res = append(res, []byte(script)...)
	res = append(res, out[i:]...)
	return res
}

// compileErrorPage is used by the CLI dev server; exported for reuse.
func CompileErrorPage(output string) string {
	return "<!doctype html><html><head><meta charset=\"utf-8\"><title>Build error</title>" +
		"<style>body{font:15px/1.5 system-ui,sans-serif;max-width:60rem;margin:3rem auto;padding:0 1rem;color:#222}pre{background:#2b1d1d;color:#ffd9d9;padding:1rem;overflow:auto;white-space:pre-wrap;border-radius:6px}</style></head>" +
		"<body><h1>Build error</h1><p>Fix the code and save: this page reloads on its own.</p><pre>" +
		html.EscapeString(strings.TrimSpace(output)) + "</pre>" + strings.ReplaceAll(devScript, "{nonce}", "") + "</body></html>"
}

// hintDetail is what a Hint adds to the development error page: the code, the
// sentence that says what to do, and where to read more.
//
// It goes above the error and above the stack because it is the part somebody
// can act on — a stack trace of framework internals says where the refusal was
// written, and never what to write instead. The caller checks Env: the repair
// is for whoever writes the code, and the person on the other side did not
// write it.
func hintDetail(err error) string {
	h := HintOf(err)
	if h == nil {
		return ""
	}
	out := h.Code
	if h.Repair != "" {
		out += "\n" + h.Repair
	}
	if h.Docs != "" {
		out += "\nhttps://trilha.dev" + h.Docs
	}
	return out + "\n\n"
}
