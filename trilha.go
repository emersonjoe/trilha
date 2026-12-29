// Package trilha is a file-based web framework for Go: pages, layouts, API
// routes and middleware are discovered from the app/ directory tree by the
// trilha CLI, which generates a typed registration file; this package is the
// runtime those generated files call into.
package trilha

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"reflect"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/emersonjoe/trilha/h"
	"github.com/emersonjoe/trilha/internal/assets"
)

// Env is the runtime environment.
type Env string

const (
	Dev  Env = "dev"
	Prod Env = "prod"
)

// Config configures an App.
type Config struct {
	// Addr is the listen address (default ":3000").
	Addr string
	// Env selects dev (stack traces, live reload, no static cache) or prod.
	Env Env
	// MaxBodyBytes limits request bodies (default 1 MiB).
	MaxBodyBytes int64
	// MaxFormMemory is how much multipart file data stays in memory before
	// net/http spills it to temporary files (default 32 MiB). It is separate
	// from MaxBodyBytes: raising the upload limit must not raise per-request
	// heap use by the same amount.
	MaxFormMemory int64
	// Logger receives structured request logs (default slog.Default()).
	Logger *slog.Logger
	// Public serves static files at the root. nil disables static files.
	Public fs.FS
	// Mounts serve static trees at URL prefixes, for the app whose disk tree
	// is not shaped like its URL tree. They match before Public, longest
	// prefix first, and fall through to it when the file is not there.
	Mounts map[string]fs.FS
	// Upstreams forward a URL prefix to an API that already exists, with the
	// credential of the session injected — the rewrite of a Next.js app, plus
	// what a rewrite has no place for. A route.go of this app always wins over
	// the prefix, so an API can be migrated endpoint by endpoint.
	Upstreams map[string]Upstream
	// CSRFForAPI also enforces CSRF tokens on route.go handlers.
	CSRFForAPI bool
	// CSRF renames the double-submit cookie, the form field and the header
	// (zero value = CSRFCookie, CSRFField, CSRFHeader), for an app embedded
	// in a host that already uses those names.
	CSRF CSRF
	// BasePath is the URL prefix the app is served under (e.g. "/docs" on
	// GitHub Pages). Read it with Ctx.Base when building links.
	BasePath string
	// Locale is the language the kit's formatters write in: "en" (the zero
	// value) or "pt-BR". It is not an i18n system and does not try to be —
	// it decides a decimal separator and three date layouts, which is what a
	// date, a size and a count need and what every application otherwise
	// rewrites by hand.
	Locale string
	// Locales is the list of languages this app answers in, the first being
	// the default: []string{"pt-BR", "ht", "fr"}. Empty keeps Locale, one
	// language for the whole process; set, it makes Ctx.Locale negotiate per
	// request — the stored preference, ?lang=, the trilha_lang cookie,
	// Accept-Language, the default — and everything that reads the locale
	// (the ui kit's formatters and labels, c.CSV, c.T) follows the request.
	Locales []string
	// LocaleOf is the preference the application itself stored, asked first
	// and before any header: auth.Auth.LocaleOf reads it from the session
	// (User.Locale), and an app that keeps it in its own table gives its own
	// function here. Returning "" means no preference, and the negotiation
	// carries on without it.
	LocaleOf func(c *Ctx) string
	// Catalog holds the application's own messages, loaded from
	// i18n/<locale>.json with LoadCatalog. Nil means c.T returns the key it
	// was given, which is what an app with a single language wants.
	Catalog *Catalog
	// TimeZone is the zone a date is shown in, by IANA name
	// ("America/Sao_Paulo"). Empty means UTC, because a server whose clock
	// happens to be local is not a decision anybody made. A name the machine
	// does not carry falls back to UTC and says so in the log, once.
	TimeZone string
	// Audit is where c.Audit writes the trail of who did what. Nil sends it to
	// the logger with kind=audit, which is enough to grep and enough to ship
	// with; an app that shows the trail on a screen gives its own sink here.
	Audit AuditSink
	// Links counts the uses of a link made with a Uses limit. Nil keeps the
	// count in the process, which is enough for one replica and for a test.
	Links LinkStore
	// Idempotency remembers the keys of the submissions already handled, so
	// the outbox of a browser that was offline can resend without doing the
	// same thing twice (see trilha.Idempotent). Nil keeps them in the
	// process, bounded and expiring, which is enough for one replica.
	Idempotency IdempotencyStore
	// Drafts is where c.Draft keeps a form in progress that is too large for
	// a cookie (over 2 KB of JSON). Nil is the common case: a wizard's draft
	// is a handful of fields and travels signed in the browser.
	Drafts DraftStore
	// Security tunes the hardening headers (zero value = defaults).
	Security Security
	// Compression gzips text responses for clients that accept it (zero
	// value = on). See Compression for what is never compressed.
	Compression Compression
	// PipeHeaders are response headers Ctx.Pipe copies from another
	// service's answer on top of the ones it always copies. It adds to that
	// list and never replaces it: Set-Cookie does not travel even when named
	// here, for the same reason it is not on the list.
	PipeHeaders []string
	// TrustedProxies lists CIDRs whose X-Forwarded-For/Proto are honoured.
	TrustedProxies []string
	// AllowedHosts refuses a request whose Host is not in the list, with 400,
	// before the router (cache poisoning, password-reset links). Empty = no
	// check. The port and the case do not count; "*.example.com" allows one
	// extra label. Loopback always passes in Dev. TRILHA_ALLOWED_HOSTS=a,b.
	AllowedHosts []string
	// RateLimit enables a global per-client limit (zero = off).
	RateLimit RateLimit
	// Secret signs cookies (TRILHA_SECRET or TRILHA_SECRET_FILE);
	// PreviousSecret still verifies.
	Secret, PreviousSecret []byte
	// Timeouts protect the server from slow clients.
	Timeouts Timeouts
	// StaticCacheControl replaces the production Cache-Control of files in
	// Public (default "public, max-age=3600"; dev always sends no-cache).
	StaticCacheControl string
	// ImportMap resolves the bare imports of the island modules, for a package
	// pinned with trilha vendor: {"three": "/vendor/three.js"}. A name ending
	// in a slash maps a folder: {"three/addons/": "/vendor/three-addons/"}. The
	// address goes out with the version of the file, like the relative imports.
	// Workers have no import map; bundle what they import.
	ImportMap map[string]string
	// Workers says what a worker script of Public may do, by path
	// ("/sim.js") or pattern ("/assets/*.worker.js", as in path.Match). A
	// worker does not inherit the policy of the page that started it: its own
	// response decides, and without an entry here that is the default policy.
	Workers map[string]WorkerPolicy
	// AssetBases gives another origin to the files under a prefix: a bucket or
	// a CDN for what is too big to travel in the binary.
	//
	//	AssetBases: map[string]string{"/models": "https://cdn.example.com/game"}
	//
	// In production Asset, Assets and island.asset answer
	// https://cdn.example.com/game/models/hero.glb?v=… and the default policy
	// lets the page load images, media, fonts and fetches from there. Scripts,
	// styles and WebAssembly always come from the app. trilha dev serves
	// everything itself. See trilha assets push.
	AssetBases map[string]string
	// StaticTypes adds media types to the ones the framework knows, by
	// extension: {".vrm": "model/gltf-binary"}. The answer does not depend on
	// the machine the binary runs on.
	StaticTypes map[string]string
	// StaticHeaders runs for every file served from Public, after the
	// defaults, and may set any header (immutable for hashed assets, CORP...).
	StaticHeaders func(name string, hdr http.Header)
	// LogRequest decides, with the response already written, whether a
	// request enters the access log. nil logs every one of them.
	LogRequest func(c *Ctx, status int, dur time.Duration) bool
	// OnSecurityEvent is called for blocked requests (CSRF, 401/403, 413, 429, panic).
	OnSecurityEvent func(SecurityEvent)
	// OnRequest wraps every request that reached a route, before the first
	// middleware. It is the seam for an optional module — tracing, profiling
	// — and carries no dependency of its own; see RequestHook.
	OnRequest RequestHook
	// DevReload controls the live-reload script injected in Dev pages; Off
	// disables it (snapshot tests, HTML diffs). TRILHA_DEV_RELOAD=off does the same.
	DevReload string
	// Observability configures the health probes, the metrics endpoint and
	// what each of them reveals.
	Observability Observability
	// CORS allows other origins to call this app (zero value = off).
	CORS CORS
}

// Timeouts are the http.Server limits. Zero fields get defaults; NoTimeout
// disables one (large uploads, long polls). Write applies to the whole
// response: streams should call Ctx.Stream or Ctx.NoWriteDeadline instead of
// disabling it globally.
type Timeouts struct {
	ReadHeader     time.Duration // 10s
	Read           time.Duration // 30s
	Write          time.Duration // 60s (use Ctx.NoWriteDeadline for streams)
	Idle           time.Duration // 120s
	MaxHeaderBytes int           // 64 KiB
	// Shutdown is how long ListenAndServe waits for in-flight requests after
	// SIGINT/SIGTERM before closing (5s).
	Shutdown time.Duration
}

// NoTimeout disables a Timeouts field (becomes 0 in http.Server).
const NoTimeout time.Duration = -1

// ConfigFromEnv builds a Config from ADDR/PORT and TRILHA_ENV. The secrets
// can come from a file instead: TRILHA_SECRET_FILE=/run/secrets/trilha is
// read once, trimmed, when TRILHA_SECRET is empty; both set is a panic.
func ConfigFromEnv() Config {
	cfg := Config{Addr: ":3000", Env: Prod}
	if p := os.Getenv("PORT"); p != "" {
		cfg.Addr = ":" + p
	}
	if a := os.Getenv("ADDR"); a != "" {
		cfg.Addr = a
	}
	if strings.EqualFold(os.Getenv("TRILHA_ENV"), "dev") {
		cfg.Env = Dev
	}
	if b := strings.TrimSuffix(os.Getenv("TRILHA_BASE_PATH"), "/"); b != "" && !strings.HasPrefix(b, "/") {
		cfg.BasePath = "/" + b
	} else {
		cfg.BasePath = b
	}
	cfg.Secret, cfg.PreviousSecret, _ = secretsFromEnv()
	if strings.EqualFold(os.Getenv("TRILHA_DEV_RELOAD"), Off) {
		cfg.DevReload = Off
	}
	if p := os.Getenv("TRILHA_TRUSTED_PROXIES"); p != "" {
		cfg.TrustedProxies = strings.Split(p, ",")
	}
	if hosts := os.Getenv("TRILHA_ALLOWED_HOSTS"); hosts != "" {
		for _, host := range strings.Split(hosts, ",") {
			if host = strings.TrimSpace(host); host != "" {
				cfg.AllowedHosts = append(cfg.AllowedHosts, host)
			}
		}
	}
	cfg.Observability.Token = os.Getenv("TRILHA_OBS_TOKEN")
	cfg.Observability.Metrics = os.Getenv("TRILHA_METRICS")
	if t := os.Getenv("TRILHA_OBS_TRUSTED"); t != "" {
		cfg.Observability.Trusted = strings.Split(t, ",")
	}
	return cfg
}

// PublicFS returns the static file system for the public directory: the
// embedded copy in prod, the on-disk directory in dev (so edits show up
// without a rebuild).
func PublicFS(embedded fs.FS, dir string) fs.FS {
	if strings.EqualFold(os.Getenv("TRILHA_ENV"), "dev") {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			return os.DirFS(dir)
		}
	}
	if embedded == nil {
		return nil
	}
	sub, err := fs.Sub(embedded, dir)
	if err != nil {
		return nil
	}
	return sub
}

// Handler function types. Every handler receives a single *Ctx.
type (
	// Next continues the middleware chain.
	Next func() error
	// PageFunc renders a page (page.go: Page).
	PageFunc func(*Ctx) (h.Node, error)
	// LayoutFunc wraps rendered children (layout.go: Layout).
	LayoutFunc func(*Ctx, h.Node) (h.Node, error)
	// HandlerFunc handles an API method or a form submission.
	HandlerFunc func(*Ctx) error
	// MiddlewareFunc intercepts a subtree (middleware.go: Middleware).
	MiddlewareFunc func(*Ctx, Next) error
	// ErrorPageFunc renders the 500 page (error.go: Error).
	ErrorPageFunc func(*Ctx, error) (h.Node, error)
)

// Route is one entry produced by the generator for App.Register.
type Route struct {
	// Pattern is the path pattern, e.g. "/blog/{slug}" or "/docs/{path...}".
	Pattern string
	// Page renders GET for page routes; nil for API routes.
	Page PageFunc
	// Methods maps HTTP methods to handlers (route.go, or form methods in page.go).
	Methods map[string]HandlerFunc
	// Layouts wrap the page, innermost first.
	Layouts []LayoutFunc
	// Middlewares run before the handler, outermost first.
	Middlewares []MiddlewareFunc
	// MiddlewaresByMethod holds chains that guard a single method
	// (MiddlewareGET, MiddlewarePOST, ... in middleware.go). The chain of a
	// method is Middlewares followed by MiddlewaresByMethod[method].
	MiddlewaresByMethod map[string][]MiddlewareFunc
	// Kind decides how errors are rendered (HTML page or JSON) and whether
	// CSRF applies. KindAuto: page.go routes are pages; route.go routes are
	// APIs, except that a browser navigation (Accept: text/html, outside
	// /api/) gets HTML error pages. `var Kind = trilha.KindPage` in the package
	// of a directory decides that directory and everything below it, the way
	// layout.go and middleware.go do, and the deepest declaration wins; a
	// directory with no route.go of its own says it in kind.go.
	Kind RouteKind
	// CORS is the cross-origin policy of this route alone, from
	// `var CORS = trilha.CORS{...}` in route.go. It answers the preflight and
	// adds the headers to every response of the route, leaving the rest of the
	// app same-origin. Nil means only the app-wide Config.CORS decides.
	CORS *CORS
	// Offline is true when the page's package declares `var Offline = true`:
	// the screen is one a service worker keeps a copy of, so it opens with no
	// network. The framework serves it exactly as before — the flag is a fact
	// the app publishes, read by App.OfflineRoutes and handed to the worker
	// by ui.OfflineScript.
	Offline bool
}

// RouteKind is the error/CSRF behaviour of a Route; see Route.Kind.
type RouteKind int

const (
	// KindAuto derives the kind from the files (page.go → page, route.go → API).
	KindAuto RouteKind = iota
	// KindPage renders errors as HTML pages and enforces CSRF on body methods.
	KindPage
	// KindAPI renders errors as JSON, whatever the Accept header says.
	KindAPI
)

// App is a configured Trilha application.
type App struct {
	shutdown []func(*App) error
	tzOnce   sync.Once
	tz       *time.Location
	cfg      Config
	log      *slog.Logger
	mux      *http.ServeMux
	pathMux  *http.ServeMux
	routes   map[string]*Route
	// matchers is every registered pattern in the form routing.go compares;
	// conflicting is the subset the Go mux refused, which the kit dispatches
	// itself (spec 148).
	matchers       []*routeMatcher
	conflicting    []*routeMatcher
	wildcardRoutes bool
	values         map[string]any
	rootLayout     LayoutFunc
	notFound       PageFunc
	errorPage      ErrorPageFunc
	exportExtra    []string
	proxies        []netip.Prefix
	limiter        *limiter
	cors           *corsPolicy
	signer         *Signer
	linkOnce       sync.Once
	links          LinkStore
	idemOnce       sync.Once
	idem           IdempotencyStore
	linkGuardOnce  sync.Once
	linkLimiter    *Limiter

	services services // service.go
	sockets  sockets  // socket.go

	metrics    *Metrics
	instrument bool
	mReq       *Counter
	mDur       *Histogram
	mInFlight  *Gauge
	mPanics    *Counter
	mSec       *Counter
	mSockets   *Gauge

	obsHealth   string
	obsMetrics  string
	obsTrusted  []netip.Prefix
	obsWarned   bool
	checks      []healthCheck
	healthMu    sync.Mutex
	healthCache *HealthReport
	healthAt    time.Time

	mounts    []mount
	upstreams []*upstream
	warnedMu  sync.Mutex
	warned    map[string]bool

	assetMu     sync.RWMutex
	staticGzip  staticGzip // versioned static files, compressed once (compress.go)
	siblings    sync.Map   // compressed file + version → whether it matches the original (compress.go)
	moduleDeps  sync.Map   // module path + "?" + version → the paths it imports (importmap.go)
	assetBases  []assetBase
	manifest    assets.Manifest // files the binary does not carry (external.go)
	assetSets   sync.Map        // patterns → the addresses they match (assetset.go)
	assets      map[string]assetVersion
	assetWarned map[string]bool
}

// New creates an App. Zero values in cfg receive defaults.
func New(cfg Config) *App {
	if cfg.Addr == "" {
		cfg.Addr = ":3000"
	}
	if cfg.Env == "" {
		cfg.Env = Prod
	}
	if cfg.MaxBodyBytes == 0 {
		cfg.MaxBodyBytes = 1 << 20
	}
	if cfg.MaxFormMemory == 0 {
		cfg.MaxFormMemory = 32 << 20
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	a := &App{
		cfg:     cfg,
		mux:     http.NewServeMux(),
		pathMux: http.NewServeMux(),
		routes:  map[string]*Route{},
		values:  map[string]any{},
	}
	a.metrics = newMetrics(cfg.Logger)
	a.registerDefaultMetrics()
	a.applyConfig()
	a.mux.HandleFunc("/", a.fallback)
	a.mux.HandleFunc("GET /_trilha/events", a.devEvents)
	// The probe mux carries it too, so a route of the app that overlapped with
	// it would be seen as a conflict here instead of panicking in the mux.
	a.pathMux.HandleFunc("/_trilha/events", func(http.ResponseWriter, *http.Request) {})
	return a
}

// applyConfig derives logger, proxies, limiter and signer from cfg. It runs
// in New and again when serving starts, so fields changed in Setup apply.
func (a *App) applyConfig() {
	cfg := &a.cfg
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	a.log = cfg.Logger
	a.metrics.log = cfg.Logger
	cfg.CSRF = cfg.CSRF.names()
	a.parseProxies()
	a.parseMounts()
	a.loadAssetBases()
	a.parseUpstreams()
	// A response without security headers has to be a decision someone can
	// find later, so it is written down once, at boot.
	if cfg.Security.Delegated {
		a.infoOnce("security-delegated", "trilha: security headers delegated to the host; this app writes none of them")
	}
	a.cors = newCORSPolicy(cfg.CORS, cfg.CSRF.Header)
	a.applyObservability()
	if cfg.RateLimit.RPS > 0 {
		if a.limiter == nil || a.limiter.cfg != cfg.RateLimit {
			a.limiter = newLimiter(cfg.RateLimit)
		}
	} else {
		a.limiter = nil
	}
	switch {
	case len(cfg.Secret) > 0:
		a.signer = NewSigner(cfg.Secret, cfg.PreviousSecret)
		// Seal derives its own key from the same secret, so an app with a
		// secret can encrypt at rest without a second variable to forget.
		setSealKeys(a, cfg.Secret, cfg.PreviousSecret)
	case cfg.Env == Dev:
		if a.signer == nil || !a.signer.ephemeral {
			a.signer = NewSigner(randomSecret())
			a.signer.ephemeral = true
			a.log.Info("trilha: TRILHA_SECRET missing; using an ephemeral key (dev)")
		}
	default:
		if a.signer == nil || a.signer.ephemeral || len(a.signer.keys) > 0 {
			// No warning here: an app with its own session never signs a
			// cookie, and a WARN in every boot that never means anything is
			// what teaches a team to stop reading WARN. SetSigned warns.
			a.signer = NewSigner()
		}
	}
}

// Env returns the runtime environment.
func (a *App) Env() Env { return a.cfg.Env }

// Values is a process-wide bag filled by Setup (database pools, caches...).
// Provide and Use are the typed door to it; this one is the glue for what has
// no type of its own.
func (a *App) Values() map[string]any { return a.values }

// typeKey names the slot of T in the values bag. It carries the package, so
// *farol.Deps and *crm.Deps are different keys, and it is derived, not typed
// by hand, which is the whole point.
func typeKey[T any]() string { return reflect.TypeOf((*T)(nil)).Elem().String() }

// Provide stores v as the app's dependency of its type, for Use to find. The
// place for it is Setup, which runs once, before the server:
//
//	trilha.Provide(a, &Deps{Pool: pool, Cfg: cfg})
//
// The values live in the App, not in a package variable, so a test suite that
// boots one server per test gives each one its own pool. Providing the same
// type twice replaces it. A dependency that may not be there — provided only
// when its configuration is — is read with Lookup instead of Use.
func Provide[T any](a *App, v T) { a.values[typeKey[T]()] = v }

// Bag is where Use reads from: a *Ctx in a handler, an *App in Setup or in a
// test that has to reach what it provided. Only those two implement it.
type Bag interface{ bag() map[string]any }

func (a *App) bag() map[string]any { return a.values }
func (c *Ctx) bag() map[string]any { return c.app.values }

// Use returns what Setup provided for T:
//
//	d := trilha.Use[*Deps](c)
//
// It panics, naming the type, when nothing was provided — the alternative is
// the zero value travelling until it is dereferenced somewhere else, which is
// a crash that says nothing about its cause. Optional? Lookup.
func Use[T any](b Bag) T {
	t, ok := Lookup[T](b)
	if !ok {
		panic("trilha: nothing provided for " + typeKey[T]() + "; call trilha.Provide(a, ...) in Setup")
	}
	return t
}

// Lookup is Use for an optional dependency: it says whether Setup provided
// one, so the provision is the only source of truth for "is it on?":
//
//	if t, ok := trilha.Lookup[*trial.Service](c); ok {
//		return t.Start(c)
//	}
//	return c.Redirect("/contact")
//
// A value provided under T's key with another type still panics: that is a
// bug in Setup, not an absent dependency.
func Lookup[T any](b Bag) (T, bool) {
	k := typeKey[T]()
	v, ok := b.bag()[k]
	if !ok {
		var zero T
		return zero, false
	}
	t, ok := v.(T)
	if !ok {
		panic("trilha: value provided for " + k + " is a " + reflect.TypeOf(v).String())
	}
	return t, true
}

// Logger returns the app logger.
func (a *App) Logger() *slog.Logger { return a.log }

// SetRootLayout sets the layout used by the not-found and error pages.
func (a *App) SetRootLayout(l LayoutFunc) { a.rootLayout = l }

// SetNotFound sets the page rendered on 404 (app/not_found.go).
func (a *App) SetNotFound(p PageFunc) { a.notFound = p }

// SetErrorPage sets the page rendered on 500 (app/error.go).
func (a *App) SetErrorPage(e ErrorPageFunc) { a.errorPage = e }

// routeOwnsCORS reports whether the path is served by a route with a policy of
// its own. Looked up only when the app has an app-wide policy to skip.
func (a *App) routeOwnsCORS(r *http.Request) bool {
	if a.cors == nil || r.Header.Get("Origin") == "" {
		return false
	}
	pat := a.matchedPattern(r)
	if pat == "" {
		return false
	}
	key := strings.TrimSuffix(pat, "{$}")
	if key != "/" {
		key = strings.TrimSuffix(key, "/")
	}
	rt, ok := a.routes[key]
	return ok && rt.CORS != nil
}

// Handler returns the root http.Handler (useful for tests and embedding).
// Like ListenAndServe, it reapplies Config changes made in Setup.
func (a *App) Handler() http.Handler {
	a.applyConfig()
	return http.HandlerFunc(a.serveHTTP)
}

// serveHTTP answers the health probe, then the observability endpoints, then
// routes.
func (a *App) serveHTTP(w http.ResponseWriter, r *http.Request) {
	// Before the Host check, and so before everything else: the probe arrives
	// by IP, never reflects the Host back (no link, no cookie, no redirect,
	// no Host-keyed cache), and a container an orchestrator cannot probe is
	// worse than a forged Host on an endpoint that only ever answers
	// pass/fail (spec 133).
	if a.obsHealth != "" && a.serveHealthProbe(w, r) {
		return
	}
	// A Host the app does not answer for gets no route, no metrics and no
	// CORS answer.
	if len(a.cfg.AllowedHosts) > 0 && a.checkHost(w, r) {
		return
	}
	// Before the router, so the preflight is answered for any route and for
	// the static files, which never reach wrap. A route that declared its own
	// var CORS is the exception: its policy decides alone, or an app-wide list
	// could never be widened for the three paths that need it.
	if a.cors != nil && !a.routeOwnsCORS(r) && a.cors.handle(w, r) {
		return
	}
	if a.obsMetrics != "" && a.serveMetricsEndpoint(w, r) {
		return
	}
	if a.instrument {
		a.mInFlight.Inc()
		defer a.mInFlight.Dec()
	}
	if !a.cfg.Compression.Disabled && acceptsGzip(r) {
		gw := newGzipWriter(w, r, a.cfg.Compression.minSize())
		defer gw.close()
		w = gw
	}
	a.dispatch(w, r)
}

// Metrics returns the process metric registry. It always exists; set
// Config.Observability.Metrics to expose it over HTTP.
func (a *App) Metrics() *Metrics { return a.metrics }

// registerDefaultMetrics declares the series the framework itself fills.
func (a *App) registerDefaultMetrics() {
	m := a.metrics
	a.mReq = m.Counter("trilha_requests_total", "Requests served, by method, registered route and status.", "method", "route", "status")
	a.mDur = m.Histogram("trilha_request_duration_seconds", "Request duration, in seconds.", nil, "method", "route")
	a.mInFlight = m.Gauge("trilha_requests_in_flight", "Requests being served right now.")
	a.mPanics = m.Counter("trilha_panics_total", "Panics recovered at the server edge.")
	a.mSec = m.Counter("trilha_security_events_total", "Requests blocked, by kind of event.", "kind")
	a.mSockets = m.Gauge("trilha_sockets_open", "Connections opened with Ctx.Socket, by registered route.", "route")
}

// ListenAndServe serves until SIGINT/SIGTERM, then shuts down gracefully.
//
// In production it refuses to listen with a signing key too short to be worth
// signing with. The refusal is here and not in New because New is what a test
// calls: somebody standing up a server is standing up, and somebody building a
// Handler() in a suite is not.
func (a *App) ListenAndServe() error {
	a.applyConfig()
	if err := a.checkSecret(); err != nil {
		return err
	}
	t := a.cfg.Timeouts
	srv := &http.Server{
		Addr:              a.cfg.Addr,
		Handler:           http.HandlerFunc(a.serveHTTP),
		ReadHeaderTimeout: or(t.ReadHeader, 10*time.Second),
		ReadTimeout:       or(t.Read, 30*time.Second),
		WriteTimeout:      or(t.Write, 60*time.Second),
		IdleTimeout:       or(t.Idle, 120*time.Second),
		MaxHeaderBytes:    orInt(t.MaxHeaderBytes, 64<<10),
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a.StartServices()
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	a.log.Info("trilha listening", "addr", a.cfg.Addr, "env", string(a.cfg.Env))
	select {
	case err := <-errc:
		// Never listened, or stopped listening: what Setup started ends too.
		stopCtx, cancel := a.shutdownBudget()
		defer cancel()
		return errors.Join(err, a.stopServices(stopCtx))
	case <-ctx.Done():
		shutdownCtx, cancel := a.shutdownBudget()
		defer cancel()
		// Shutdown does not wait for a hijacked connection nor tells it
		// anything, so the sockets are ended beside it, within the same budget.
		ended := make(chan error, 1)
		go func() { ended <- a.endSockets(shutdownCtx) }()
		err := srv.Shutdown(shutdownCtx)
		return errors.Join(err, <-ended, a.runShutdown())
	}
}

// checkSecret refuses a production app whose key is too short. Everything the
// signature protects — the session cookie, the flash, a public link, a sealed
// column — is worth exactly what the key is worth, and a key somebody typed is
// worth an afternoon.
//
// In dev it is a line in the log, once: a development secret is a development
// secret, and refusing to start would be the framework getting in the way of
// the one place where it should not.
func (a *App) checkSecret() error {
	n := len(a.cfg.Secret)
	if n >= MinSecretLen {
		return nil
	}
	// No secret at all is a different thing and already has an answer: signing
	// fails loudly with ErrNoSecret wherever it is attempted, and `trilha
	// audit` is critical about it for an app that signs and quiet for an app
	// that does not. Refusing to start here too would stop an app that signs
	// nothing, which is the framework getting in the way of somebody who owes
	// it nothing.
	//
	// A secret that exists and is short is not that. It is somebody who meant
	// to configure signing and typed a word.
	if n == 0 {
		return nil
	}
	if a.cfg.Env == Dev {
		a.warnOnce("secret:short", "trilha: TRILHA_SECRET is short for production",
			"bytes", n, "minimum", MinSecretLen, "fix", "trilha secret")
		return nil
	}
	// The number is on the message because "too short" leaves somebody
	// counting characters, and the command is on it because "generate one"
	// without saying how is half an instruction.
	return NewHint(ErrSecretShort,
		fmt.Errorf("trilha: TRILHA_SECRET has %d bytes and the minimum is %d", n, MinSecretLen))
}

// OnShutdown registers fn to run after the server stopped accepting requests
// and the sockets and services ended (close pools, flush logs). Hooks run in reverse registration order; setup.go
// may export func Shutdown(a *trilha.App) error, which the generated main
// registers for you.
func (a *App) OnShutdown(fn func(*App) error) { a.shutdown = append(a.shutdown, fn) }

// RunShutdown ends the sockets and the services, runs the shutdown hooks,
// newest first, and answers whatever they answered. ListenAndServe calls it when the server stops; it is exported
// so a test can assert what a hook writes on the way out — a flush nobody can
// trigger is a flush nobody can check.
func (a *App) RunShutdown() error { return a.runShutdown() }

func (a *App) runShutdown() error {
	// A budget for each: a socket that used all of its own must not leave the
	// services with none.
	var errs []error
	for _, stop := range []func(context.Context) error{a.endSockets, a.stopServices} {
		ctx, cancel := a.shutdownBudget()
		errs = append(errs, stop(ctx))
		cancel()
	}
	for i := len(a.shutdown) - 1; i >= 0; i-- {
		if err := a.shutdown[i](a); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func or(v, def time.Duration) time.Duration {
	switch {
	case v == NoTimeout:
		return 0
	case v == 0:
		return def
	}
	return v
}

func orInt(v, def int) int {
	if v == 0 {
		return def
	}
	return v
}

// Fatal logs a fatal error and exits, ignoring the normal server-closed error.
func Fatal(err error) {
	if err == nil || errors.Is(err, http.ErrServerClosed) {
		return
	}
	slog.Error("trilha: fatal", "err", err)
	os.Exit(1)
}

// Config returns the live configuration for adjustment in Setup. Every field
// may be changed there: per-request fields (Security, Public, MaxBodyBytes,
// CSRFForAPI, BasePath, OnSecurityEvent, Static*) are read on each request;
// derived fields (Logger, Secret/PreviousSecret, RateLimit, TrustedProxies)
// are reapplied when serving starts (ListenAndServe, Handler, Export); Addr
// and Timeouts are read by ListenAndServe. To build the Config before New,
// export func Config(cfg *trilha.Config) in app/setup.go.
func (a *App) Config() *Config { return &a.cfg }

// location resolves Config.TimeZone once and remembers it, including the
// failure: loading a zone reads the filesystem, and a page that shows fifty
// dates would otherwise read it fifty times.
func (a *App) location() *time.Location {
	a.tzOnce.Do(func() {
		a.tz = time.UTC
		name := strings.TrimSpace(a.cfg.TimeZone)
		if name == "" {
			return
		}
		loc, err := time.LoadLocation(name)
		if err != nil {
			a.warnOnce("timezone:"+name, "trilha: unknown time zone, showing dates in UTC",
				"timezone", name, "error", err)
			return
		}
		a.tz = loc
	})
	return a.tz
}

// linkStore is where the uses of a limited link are counted; nil keeps them in
// the process, which is honest about one replica and said once.
func (a *App) linkStore() LinkStore {
	a.linkOnce.Do(func() {
		if a.cfg.Links == nil {
			a.links = &memLinks{}
			a.infoOnce("links:memory", "trilha: link uses counted in memory; a second replica would not see them")
			return
		}
		a.links = a.cfg.Links
	})
	return a.links
}

// linkGuard is the budget for getting a token wrong. Guessing a token in a URL
// is brute force, and the answer to brute force is that wrong answers cost
// something.
//
// It is a refilling budget and not a lockout, which is a deliberate difference
// from what the issue proposed: an hour of blocking keyed by address turns one
// clumsy person behind an office NAT into an outage for everybody behind it,
// and the property that matters — guessing becomes infeasible — is the same.
func (a *App) linkGuard() *Limiter {
	a.linkGuardOnce.Do(func() {
		a.linkLimiter = NewLimiter(RateLimit{RPS: 1.0 / 120, Burst: 5})
	})
	return a.linkLimiter
}
