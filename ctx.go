package trilha

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/emersonjoe/trilha/h"
)

type routeKind int

const (
	kindPage routeKind = iota
	kindAPI
)

// Ctx wraps one request/response pair. It is created per request and is not
// safe for use from other goroutines after the handler returns.
type Ctx struct {
	w            *responseWriter
	r            *http.Request
	app          *App
	route        *Route
	kind         routeKind
	values       map[string]any
	title        string
	status       int
	requestID    string
	formErr      error
	parsed       bool
	nonce        string
	nonceAsked   bool
	secEmitted   bool
	traceID      string
	traceParsed  bool
	logger       *slog.Logger
	fragment     string
	fragParsed   bool
	islandLoader bool
	islandSrcs   []string   // the modules c.Island mounted, for the import map
	head         []headItem // Head, Stylesheet, Meta, Canonical (head.go)
	bodyClass    []string
	bodyAttrs    [][2]string
	bare         bool
	layoutDepth  int       // which layout is running; 0 is the page
	islandEager  []string  // the ones without IslandLazy, for modulepreload
	preloads     []preload // Ctx.Preload
	rawBody      io.ReadCloser
	flashOut     []Flash
	flashIn      []Flash
	flashRead    bool
	locale       string
	localeDone   bool
}

func newCtx(a *App, w *responseWriter, r *http.Request, kind routeKind) *Ctx {
	id := r.Header.Get("X-Request-ID")
	if !validRequestID(id) {
		var b [8]byte
		_, _ = rand.Read(b[:])
		id = hex.EncodeToString(b[:])
	}
	c := &Ctx{w: w, r: r, app: a, kind: kind, values: map[string]any{}, requestID: id}
	// The Ctx travels in the request context so that a renderer which only
	// receives *http.Request — html/template, templ, a plain handler — can
	// still reach the nonce and the CSRF token. What travels is the Ctx and
	// not the two values because both are lazy: reading the token is what
	// creates its cookie, and computing it up front would put a Set-Cookie on
	// every response of the app.
	c.r = r.WithContext(context.WithValue(r.Context(), reqCtxKey{}, c))
	w.before = c.writeFlashes
	return c
}

type reqCtxKey struct{}

// validRequestID accepts the caller's X-Request-ID — a proxy's, so the two logs
// line up — only when it looks like one: up to 128 letters, digits and ._:-.
// It is written to every log line, the problem+json and the upstream; anything
// else is replaced by a fresh id rather than carried there.
func validRequestID(id string) bool {
	if id == "" || len(id) > 128 {
		return false
	}
	for i := 0; i < len(id); i++ {
		b := id[i]
		if !('a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' || '0' <= b && b <= '9' ||
			b == '-' || b == '_' || b == '.' || b == ':') {
			return false
		}
	}
	return true
}

// ctxOf returns the Ctx of a request served by Trilha, or nil.
func ctxOf(r *http.Request) *Ctx {
	if r == nil {
		return nil
	}
	c, _ := r.Context().Value(reqCtxKey{}).(*Ctx)
	return c
}

// Request returns the underlying *http.Request.
func (c *Ctx) Request() *http.Request { return c.r }

// Writer returns the underlying http.ResponseWriter.
func (c *Ctx) Writer() http.ResponseWriter { return c.w }

// Context returns the request context.
func (c *Ctx) Context() context.Context { return c.r.Context() }

// SetContext replaces the request context, so a middleware can pass values
// to code that only receives *http.Request (templates, stdlib helpers).
func (c *Ctx) SetContext(ctx context.Context) { c.r = c.r.WithContext(ctx) }

// SetRequest replaces the request (rewritten URL, wrapped body...). Values
// already read from the old request (form, request id) are kept.
func (c *Ctx) SetRequest(r *http.Request) { c.r = r }

// App returns the application.
func (c *Ctx) App() *App { return c.app }

// Env returns the runtime environment.
func (c *Ctx) Env() Env { return c.app.cfg.Env }

// Fragment returns the part of the page this request asked for, or "" on a
// normal navigation. It is the whole protocol: the same route serves the page
// and the piece, and decides what to return.
//
//	func Page(c *trilha.Ctx) (h.Node, error) {
//		lista := listaDe(c)
//		if c.Fragment() == "lista" {
//			return lista, nil // sem layouts
//		}
//		return h.Div(busca(), lista), nil
//	}
//
// A fragment response carries no layout, no document envelope and no dev
// script; every HTML response gets Vary: Trilha-Fragment so a cache never
// serves one in place of the other.
func (c *Ctx) Fragment() string {
	if !c.fragParsed {
		c.fragParsed = true
		// Canonical spelling: Header.Get would allocate otherwise.
		c.fragment = c.r.Header.Get(fragmentHeader)
		if len(c.fragment) > 128 {
			c.fragment = "" // um alvo desse tamanho é abuso, não um id
		}
	}
	return c.fragment
}

// RequestID returns the X-Request-ID header or a generated id.
func (c *Ctx) RequestID() string { return c.requestID }

// Standalone reports the browser's last declaration that this app is running
// in installed/standalone mode. Browsers do not send that fact in HTTP, so the
// PWA helper records it in a non-sensitive cookie; treat this as a UI hint,
// never as authorization or device identity.
func (c *Ctx) Standalone() bool {
	cookie, err := c.r.Cookie("trilha_standalone")
	return err == nil && cookie.Value == "1"
}

// Param returns a path parameter ({slug} or {path...}).
func (c *Ctx) Param(name string) string { return c.r.PathValue(name) }

// Pattern returns the template of the route that matched, e.g.
// "/blog/{slug}" — the aggregatable form of Request().URL.Path, and the one
// thing a handler cannot rebuild from the parameters it reads one by one. It
// is empty for what the fallback answered (a static file, a 404, a
// trailing-slash redirect), where the concrete path is user input and no
// template exists to stand for it.
func (c *Ctx) Pattern() string {
	if c.route == nil {
		return ""
	}
	return c.route.Pattern
}

// Query returns the first value of a query-string parameter.
func (c *Ctx) Query(name string) string { return c.r.URL.Query().Get(name) }

// parseForm parses the form once, honouring the body size limit.
func (c *Ctx) parseForm() error {
	if c.parsed {
		return c.formErr
	}
	c.parsed = true
	ct := c.r.Header.Get("Content-Type")
	var err error
	if strings.HasPrefix(ct, "multipart/form-data") {
		err = c.r.ParseMultipartForm(c.app.cfg.MaxFormMemory)
	} else {
		err = c.r.ParseForm()
	}
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			c.formErr = &HTTPError{Code: http.StatusRequestEntityTooLarge, Message: "body too large"}
		} else {
			c.formErr = &HTTPError{Code: http.StatusBadRequest, Message: "invalid form"}
		}
	}
	return c.formErr
}

// removeUploads deletes the temporary files of a multipart form when the
// request ends. net/http does that only for the request it handed out; the
// Ctx parses its own copy (newCtx, SetContext), so without this every upload
// over MaxFormMemory stayed on disk for good.
func (c *Ctx) removeUploads() {
	if f := c.r.MultipartForm; f != nil {
		_ = f.RemoveAll()
	}
}

// Form returns a form field (POST body or query string). Returns "" if the
// form cannot be parsed; use FormErr to distinguish.
func (c *Ctx) Form(name string) string {
	_ = c.parseForm()
	return c.r.FormValue(name)
}

// FormErr returns the error from parsing the form, if any (413 or 400).
func (c *Ctx) FormErr() error { return c.parseForm() }

// BindJSON decodes the request body into v. Returns an HTTPError 400 on
// malformed JSON and 413 when the body exceeds the limit.
func (c *Ctx) BindJSON(v any) error {
	dec := json.NewDecoder(c.r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return &HTTPError{Code: http.StatusRequestEntityTooLarge, Message: "body too large"}
		}
		return &HTTPError{Code: http.StatusBadRequest, Message: "invalid JSON: " + err.Error()}
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.Elem().Kind() != reflect.Struct {
		return nil // a map or a slice: there are no tags to apply
	}
	return validated(v, rv, nil)
}

// Header sets a response header.
func (c *Ctx) Header(k, v string) { c.w.Header().Set(k, v) }

// Status sets the status code used by the next page render.
func (c *Ctx) Status(code int) { c.status = code }

// JSON writes a JSON response.
func (c *Ctx) JSON(code int, v any) error {
	c.w.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.w.WriteHeader(code)
	enc := json.NewEncoder(c.w)
	return enc.Encode(v)
}

// Text writes a plain-text response.
func (c *Ctx) Text(code int, s string) error {
	c.w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.w.WriteHeader(code)
	_, err := c.w.Write([]byte(s))
	return err
}

// HTML renders a node as the whole response, without layouts.
func (c *Ctx) HTML(code int, n h.Node) error {
	return c.app.writeHTML(c, code, n)
}

// Redirect returns a redirect error (303). Use as `return c.Redirect("/x")`.
func (c *Ctx) Redirect(url string) error { return Redirect(url) }

// IsPrefetch reports whether this GET is a prefetch: the kit asked for the
// page because the pointer rested on a link (ui.Prefetch), or the browser
// speculated, and nobody has clicked yet. A route whose reading has a side
// effect that may be skipped — a view counter, a "recently seen" list — does
// it only when IsPrefetch is false. The click that follows uses the prefetched
// answer and does not ask again, so a reading that must be recorded every time
// (an access log) keeps its links out with ui.NoPrefetch; see Audit.
func (c *Ctx) IsPrefetch() bool {
	return strings.Contains(c.r.Header.Get("Sec-Purpose"), "prefetch") || c.r.Header.Get("Purpose") == "prefetch"
}

// RedirectReload is Redirect for a destination whose frame differs (login,
// logout, organization): a client navigating in place loads it whole.
func (c *Ctx) RedirectReload(url string) error { return RedirectReload(url) }

// PushURL tells the kit, on a fragment answer, which address rebuilds the
// state this answer drew — a POST that created document 7 and answered its
// panel says c.PushURL("/docs/7"), and the bar goes there as a new history
// entry. ReplaceURL does the same without a new entry, and ReplaceURL("")
// keeps the address as it is, over what the link would have pushed.
//
// The contract is the PRG's: the address is a GET that draws this screen, so
// reload, Back and a shared link show it again. Like Redirect, only a path of
// this site is taken (prefix it with c.Base() under a BasePath); anything
// else is dropped, with a warning in dev. On a full page it writes nothing —
// the address is already the one in the bar.
func (c *Ctx) PushURL(path string) { c.declareURL(pushURLHeader, path) }

// ReplaceURL is PushURL without a new history entry. See PushURL.
func (c *Ctx) ReplaceURL(path string) {
	if path == "" {
		if c.Fragment() != "" {
			c.w.Header().Set(replaceURLHeader, "false")
		}
		return
	}
	c.declareURL(replaceURLHeader, path)
}

func (c *Ctx) declareURL(header, path string) {
	if c.Fragment() == "" {
		return
	}
	if !localPath(path) {
		if c.Env() == Dev {
			c.Log().Warn("trilha: the address declared for the history leaves this site; ignored",
				"header", header, "url", path, "fix", "pass a path of this site, like Redirect")
		}
		return
	}
	c.w.Header().Set(header, path)
}

// RedirectExternal sends the visitor to another site, and says so. See
// Redirect for why leaving needs a name of its own.
func (c *Ctx) RedirectExternal(url string) error { return RedirectExternal(url) }

// Cookie returns a request cookie.
func (c *Ctx) Cookie(name string) (*http.Cookie, error) { return c.r.Cookie(name) }

// SetCookie adds a Set-Cookie header.
func (c *Ctx) SetCookie(ck *http.Cookie) { http.SetCookie(c.w, ck) }

// Set stores a per-request value (typically from middleware).
func (c *Ctx) Set(key string, v any) { c.values[key] = v }

// Get reads a per-request value; nil when absent.
func (c *Ctx) Get(key string) any { return c.values[key] }

// Title returns the page title set by the page (for layouts).
func (c *Ctx) Title() string { return c.title }

// SetTitle sets the page title; layouts read it with Title.
func (c *Ctx) SetTitle(t string) { c.title = t }

// NoWriteDeadline disables the server write timeout for this response; call
// it before streaming (SSE, long downloads). A writer with no deadline to
// remove (a test recorder, an export) is not an error.
func (c *Ctx) NoWriteDeadline() error {
	return ignoreUnsupported(http.NewResponseController(c.w).SetWriteDeadline(time.Time{}))
}

// NoReadDeadline disables the server read timeout for this request; call it
// before reading a body that may take longer than Timeouts.Read (an upload on
// a slow link).
func (c *Ctx) NoReadDeadline() error {
	return ignoreUnsupported(http.NewResponseController(c.w).SetReadDeadline(time.Time{}))
}

func ignoreUnsupported(err error) error {
	if errors.Is(err, http.ErrNotSupported) {
		return nil
	}
	return err
}

// AllowBody raises (or lowers) the body limit for this request only, leaving
// Config.MaxBodyBytes in place for every other route. Call it before reading
// the body:
//
//	func POST(c *trilha.Ctx) error {
//		c.AllowBody(8 << 20)
//		…
//	}
//
// Called after the body started being read, the new limit counts from there.
// Going over it still answers 413.
func (c *Ctx) AllowBody(n int64) {
	if c.rawBody == nil {
		return
	}
	c.r.Body = http.MaxBytesReader(c.w, c.rawBody, n)
}

// Hijack takes the connection over, so a handler can speak another protocol on
// it — WebSocket, above all. Trilha does not implement WebSocket: it is a
// transport, it touches nothing else in the framework, and a library in the
// app's own go.mod does it better than 400 lines here would. What Trilha owes
// is the way out, and this is it.
//
// The read and write deadlines are cleared before the connection is returned
// (an idle socket is a WebSocket's normal state, not a stuck request), and the
// framework writes nothing else to the response: the log records 101 and the
// connection is the handler's until it closes it. Middleware, CSRF and
// authentication have already run.
func (c *Ctx) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, rw, err := http.NewResponseController(c.w).Hijack()
	if err != nil {
		return nil, nil, err
	}
	_ = conn.SetDeadline(time.Time{})
	c.w.hijacked = true
	c.w.status = http.StatusSwitchingProtocols
	return conn, rw, nil
}

// Written reports whether the response has already started.
func (c *Ctx) Written() bool { return c.w.wrote }

// responseWriter tracks status and bytes for logging and error handling.
type responseWriter struct {
	http.ResponseWriter
	status   int
	wrote    bool
	hijacked bool
	bytes    int
	before   func() // last chance to set a header, run once
}

// Hijack makes the response satisfy http.Hijacker, which is what a WebSocket
// library asserts on. The wrapper is why it has to be here: without it the
// assertion fails and Trilha closes the door it tells people to use.
func (w *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return http.NewResponseController(w.ResponseWriter).Hijack()
}

func (w *responseWriter) WriteHeader(code int) {
	if w.wrote || w.hijacked {
		return
	}
	if w.before != nil {
		f := w.before
		w.before = nil
		f()
	}
	w.wrote = true
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *responseWriter) Write(b []byte) (int, error) {
	if w.hijacked {
		return len(b), nil // the connection belongs to the handler now
	}
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += n
	return n, err
}

func (w *responseWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		if !w.wrote {
			w.WriteHeader(http.StatusOK)
		}
		f.Flush()
	}
}

// Unwrap lets http.ResponseController reach the original writer.
func (w *responseWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// Location is the zone a date is shown in. An empty Config.TimeZone means UTC,
// because a server whose clock happens to be local is not a decision anybody
// made; a name the machine does not carry falls back to UTC and says so in the
// log, once — a silent fallback would show every timestamp shifted and nothing
// would look broken.
func (c *Ctx) Location() *time.Location { return c.app.location() }
