package trilha

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"slices"
	"sort"
	"strings"

	"github.com/emersonjoe/trilha/h"
)

// Off disables a security header when assigned to its field.
const Off = "off"

// Security configures the hardening headers sent with every response. The
// zero value means "defaults"; set a field to Off to drop that header.
type Security struct {
	// CSP is the Content-Security-Policy. Empty = default policy with a
	// per-request nonce for scripts; the text may contain {nonce}.
	CSP string
	// CSPExtra adds sources to directives of the default policy, e.g.
	// {"style-src": {"https://fonts.googleapis.com"}}.
	CSPExtra map[string][]string
	// CSPRemove takes sources out of directives of the default policy, e.g.
	// {"style-src": {"'unsafe-inline'"}} for an app that writes no style
	// attribute. It edits the default instead of replacing it, so what
	// depends on the default — Ctx.Inline relaxing frame-ancestors for a
	// document of the same origin — keeps working. A directive left with
	// nothing is written as 'none'. Ignored when CSP is set.
	CSPRemove map[string][]string
	// HSTS is sent only over HTTPS (TLS or a trusted proxy saying so).
	HSTS string
	// PermissionsPolicy restricts browser features.
	PermissionsPolicy string
	// COOP is Cross-Origin-Opener-Policy.
	COOP string
	// COEP is Cross-Origin-Embedder-Policy, on every response. Empty sends
	// none: it makes the browser refuse images and scripts of origins that did
	// not opt in, so it is for a site that is isolated as a whole. For one
	// page, Ctx.CrossOriginIsolate.
	COEP string
	// CORP is Cross-Origin-Resource-Policy, on every response, public/
	// included: "same-origin" keeps other sites from embedding what this one
	// serves. Empty sends none, because an app's logo in somebody else's page
	// or a preview image in a chat are embeds too.
	CORP string
	// FrameOptions is X-Frame-Options.
	FrameOptions string
	// Referrer is Referrer-Policy.
	Referrer string
	// Delegated says the response headers belong to whoever is in front —
	// the server an embedded app is mounted in. The app then writes none of
	// them, X-Content-Type-Options included, so the policy of the host
	// reaches the visitor unchanged on the app's routes too. It is a
	// different statement from Off on every field: Off is "not this policy",
	// this is "not my responsibility".
	Delegated bool
	// Nonce supplies the CSP nonce of the host, one call per request that
	// asks for it. With it Ctx.Nonce stops drawing its own, so NonceAttr
	// renders a nonce that is really in the policy the visitor received. An
	// empty answer means the host has no nonce for this request, and then
	// NonceAttr renders no attribute at all.
	Nonce func(*http.Request) string
}

const (
	defaultHSTS        = "max-age=31536000; includeSubDomains"
	defaultPermissions = "camera=(), microphone=(), geolocation=(), payment=(), usb=()"
	defaultCOOP        = "same-origin"
	defaultFrame       = "DENY"
	defaultReferrer    = "strict-origin-when-cross-origin"
)

// ReportPath is where a browser sends what a policy refused, in dev. It is
// answered by trilha dev, not by the application: the point is the terminal.
const ReportPath = "/_trilha/csp"

// defaultCSP lists the default policy directives in order.
var defaultCSP = [][2]string{
	{"default-src", "'self'"},
	{"script-src", "'self' 'nonce-{nonce}'"},
	{"style-src", "'self' 'unsafe-inline'"},
	{"img-src", "'self' data:"},
	{"font-src", "'self'"},
	{"connect-src", "'self'"},
	{"frame-ancestors", "'none'"},
	{"base-uri", "'self'"},
	{"form-action", "'self'"},
}

func pick(v, def string) string {
	switch v {
	case "":
		return def
	case Off:
		return ""
	}
	return v
}

// csp renders the policy for one request.
func (s *Security) csp(nonce string) string {
	if s.CSP == Off {
		return ""
	}
	if s.CSP != "" {
		return strings.ReplaceAll(s.CSP, "{nonce}", nonce)
	}
	seen := map[string]bool{}
	parts := make([]string, 0, len(defaultCSP)+len(s.CSPExtra))
	for _, d := range defaultCSP {
		seen[d[0]] = true
		v := d[1]
		if gone := s.CSPRemove[d[0]]; len(gone) > 0 {
			var keep []string
			for _, tok := range strings.Fields(v) {
				if !slices.Contains(gone, tok) {
					keep = append(keep, tok)
				}
			}
			v = strings.Join(keep, " ")
		}
		if extra := s.CSPExtra[d[0]]; len(extra) > 0 {
			v = strings.TrimSpace(v + " " + strings.Join(extra, " "))
		}
		if v == "" {
			v = "'none'"
		}
		parts = append(parts, d[0]+" "+v)
	}
	var extraDirs []string
	for d := range s.CSPExtra {
		if !seen[d] {
			extraDirs = append(extraDirs, d)
		}
	}
	sort.Strings(extraDirs)
	for _, d := range extraDirs {
		parts = append(parts, d+" "+strings.Join(s.CSPExtra[d], " "))
	}
	return strings.ReplaceAll(strings.Join(parts, "; "), "{nonce}", nonce)
}

// applySecurity writes the hardening headers for a request.
func (a *App) applySecurity(c *Ctx) {
	h := c.w.Header()
	s := &a.cfg.Security
	if s.Delegated {
		return
	}
	h.Set("X-Content-Type-Options", "nosniff")
	if v := pick(s.FrameOptions, defaultFrame); v != "" {
		h.Set("X-Frame-Options", v)
	}
	if v := pick(s.Referrer, defaultReferrer); v != "" {
		h.Set("Referrer-Policy", v)
	}
	if v := pick(s.PermissionsPolicy, defaultPermissions); v != "" {
		h.Set("Permissions-Policy", v)
	}
	if v := pick(s.COOP, defaultCOOP); v != "" {
		h.Set("Cross-Origin-Opener-Policy", v)
	}
	if v := pick(s.COEP, ""); v != "" {
		h.Set("Cross-Origin-Embedder-Policy", v)
	}
	if v := pick(s.CORP, ""); v != "" {
		h.Set("Cross-Origin-Resource-Policy", v)
	}
	if v := s.csp(c.Nonce()); v != "" {
		// In dev the browser has somebody to tell: trilha dev answers at
		// ReportPath and prints the refusal in the terminal, where the person
		// is actually looking. In production none of this exists — a policy
		// that reports to an address nobody serves is noise in the browser of
		// whoever uses the application.
		if c.Env() == Dev && !strings.Contains(v, "report-uri") {
			v += "; report-uri " + ReportPath + "; report-to trilha"
			h.Set("Reporting-Endpoints", `trilha="`+ReportPath+`"`)
		}
		h.Set("Content-Security-Policy", v)
		a.allowAssetOrigins(h)
	}
	if c.isSecure() {
		if v := pick(s.HSTS, defaultHSTS); v != "" {
			h.Set("Strict-Transport-Security", v)
		}
	}
}

// Security returns the security settings for adjustment in Setup.
func (a *App) Security() *Security { return &a.cfg.Security }

// Nonce returns the per-request CSP nonce for inline scripts. In an app
// embedded in a host that owns the policy, Security.Nonce answers instead,
// and an empty answer means this request has no nonce.
func (c *Ctx) Nonce() string {
	if c.nonce != "" || c.nonceAsked {
		return c.nonce
	}
	c.nonceAsked = true
	if f := c.app.cfg.Security.Nonce; f != nil {
		c.nonce = f(c.r)
		return c.nonce
	}
	var b [16]byte
	_, _ = rand.Read(b[:])
	c.nonce = base64.RawStdEncoding.EncodeToString(b[:])
	return c.nonce
}

// NonceFrom returns the CSP nonce of a request Trilha is serving, for a
// renderer that only receives the *http.Request: html/template, templ, a
// handler of your own. It is the same value c.Nonce() gives, and the same one
// the Content-Security-Policy of this response announces. A request that did
// not come through Trilha has no nonce, and the answer is "" — the same answer
// as an app embedded in a host that owns the policy.
//
//	{{if .Nonce}}<script nonce="{{.Nonce}}">…</script>{{end}}
func NonceFrom(r *http.Request) string {
	if c := ctxOf(r); c != nil {
		return c.Nonce()
	}
	return ""
}

// NonceAttr renders the nonce attribute for an inline <script>:
// h.Script(trilha.NonceAttr(c), h.Raw(js)). It renders nothing when the
// request has no nonce, because nonce="" is the same lie in another shape.
func NonceAttr(c *Ctx) h.Node {
	n := c.Nonce()
	if n == "" {
		return h.Group()
	}
	return h.Attr("nonce", n)
}

// allowSameOriginFrame lets this one response be shown inside a page of the
// same origin. The default hardening sends X-Frame-Options: DENY and
// frame-ancestors 'none' on everything, which is right for a page and wrong
// for a document that exists to be framed: a PDF beside its metadata is the
// screen every document application has.
//
// It touches this response only, and only the two headers that say who may
// frame it — never the rest of the policy. An app that wrote its own
// Security.CSP is left exactly as it is: a hand-written policy is a decision,
// and quietly editing somebody's decision is worse than a blank iframe.
func (c *Ctx) allowSameOriginFrame() {
	s := &c.app.cfg.Security
	if s.Delegated || s.CSP != "" {
		return
	}
	h := c.w.Header()
	if h.Get("X-Frame-Options") != "" {
		h.Set("X-Frame-Options", "SAMEORIGIN")
	}
	csp := h.Get("Content-Security-Policy")
	if csp == "" {
		return
	}
	h.Set("Content-Security-Policy", strings.ReplaceAll(csp, "frame-ancestors 'none'", "frame-ancestors 'self'"))
}
