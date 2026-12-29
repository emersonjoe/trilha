package trilha

import (
	"net/http"
	"path"
	"slices"
	"strings"
)

// The page of a drawing application — a canvas with WebGL, workers,
// WebAssembly — needs three or four things the default policy refuses, and
// needs them alone: widening Security.CSPExtra for it widens every page of the
// site. The methods here relax one response, each for one thing, by editing
// the policy that response already carries — so they work the same over the
// default policy and over a Security.CSP written by hand, where the call in
// the route is the decision.

// AllowWasm lets this page compile WebAssembly ('wasm-unsafe-eval' in
// script-src). It is not 'unsafe-eval': a string still never becomes code. A
// worker is a document of its own with a policy of its own; for one that
// compiles WebAssembly see Config.Workers.
//
// Like the other relaxations, call it in Page, before anything is written.
func (c *Ctx) AllowWasm() { c.relaxCSP("AllowWasm", "script-src", "'wasm-unsafe-eval'") }

// AllowBlobWorkers lets this page start a worker from a blob: address, which
// is how a library that carries its worker inside its own bundle does it
// (three.js decoders, map renderers). A worker that is a file of public/ needs
// nothing: script-src 'self' already covers new Worker("/sim.js").
func (c *Ctx) AllowBlobWorkers() { c.relaxCSP("AllowBlobWorkers", "worker-src", "blob:") }

// AllowBlobImages lets this page show and read images it built in memory:
// blob: in img-src, for an <img>, and in connect-src, because texture loaders
// fetch the blob to decode it off the main thread. Only a script of this
// origin can create a blob: address of this origin, so neither one opens a
// way out.
func (c *Ctx) AllowBlobImages() {
	c.relaxCSP("AllowBlobImages", "img-src", "blob:")
	c.relaxCSP("AllowBlobImages", "connect-src", "blob:")
}

// CrossOriginIsolate makes this page cross-origin isolated
// (crossOriginIsolated is true), which is what gives it SharedArrayBuffer and
// precise timers: Cross-Origin-Opener-Policy same-origin and
// Cross-Origin-Embedder-Policy require-corp, on this response only.
//
// The files of public/ load as before — same origin asks for nothing — but an
// image, script or frame of another origin loads only if that origin sends
// Cross-Origin-Resource-Policy or CORS headers; trilha dev prints the ones the
// browser refused. A worker has to carry the header itself, or the browser
// does not start it: declare it in Config.Workers with Isolated.
func (c *Ctx) CrossOriginIsolate() {
	if !c.canRelax("CrossOriginIsolate") {
		return
	}
	hd := c.w.Header()
	hd.Set("Cross-Origin-Opener-Policy", "same-origin")
	v := coepIsolated
	if c.Env() == Dev {
		v += `; report-to="trilha"`
		if hd.Get("Reporting-Endpoints") == "" {
			hd.Set("Reporting-Endpoints", `trilha="`+ReportPath+`"`)
		}
	}
	hd.Set("Cross-Origin-Embedder-Policy", v)
	hd.Set(reloadHeader, "1")
}

const coepIsolated = "require-corp"

// WorkerPolicy is what one worker script of public/ may do; see
// Config.Workers.
type WorkerPolicy struct {
	// Isolated sends Cross-Origin-Embedder-Policy: require-corp with the
	// script. A page that called CrossOriginIsolate cannot start a worker
	// without it.
	Isolated bool
	// Wasm lets the worker compile WebAssembly.
	Wasm bool
}

// workerPolicy is the union of the entries of Config.Workers that match name,
// the path of a file in public/ without the leading slash.
func (a *App) workerPolicy(name string) (p WorkerPolicy) {
	for pattern, w := range a.cfg.Workers {
		if ok, _ := path.Match(strings.TrimPrefix(pattern, "/"), name); ok {
			p.Isolated = p.Isolated || w.Isolated
			p.Wasm = p.Wasm || w.Wasm
		}
	}
	return p
}

// applyWorkerPolicy writes the headers of a declared worker script.
func (a *App) applyWorkerPolicy(hd http.Header, name string) {
	if len(a.cfg.Workers) == 0 || a.cfg.Security.Delegated {
		return
	}
	p := a.workerPolicy(name)
	if p.Isolated {
		hd.Set("Cross-Origin-Embedder-Policy", coepIsolated)
	}
	if p.Wasm {
		addCSPSource(hd, "script-src", "'wasm-unsafe-eval'")
	}
}

// canRelax says whether the headers of this response can still change, and
// are this app's to change. Too late is a line in the log naming the call: the
// browser's refusal would say nothing about the cause.
func (c *Ctx) canRelax(call string) bool {
	if c.app.cfg.Security.Delegated {
		return false
	}
	if c.w.wrote {
		c.app.warnOnce("relax:"+call+":"+c.Pattern(), "trilha: "+call+" after the response started; the header is already out",
			"route", c.Pattern(), "fix", "call it in Page, before returning the node, not inside ui.Defer")
		return false
	}
	return true
}

func (c *Ctx) relaxCSP(call, directive, source string) {
	if !c.canRelax(call) {
		return
	}
	hd := c.w.Header()
	addCSPSource(hd, directive, source)
	// The policy belongs to the document, not to the address: a page swapped in
	// by client navigation keeps the policy of the one it was swapped into. So
	// this page asks to be loaded for real (ui.nav.js reads the header), and
	// ui.NavigateScript leaves itself out of it, or its relaxation would follow
	// whoever leaves.
	hd.Set(reloadHeader, "1")
}

// cspFallback is where the browser looks when a directive is not in the
// policy, in order (CSP Level 3, §6.8.1).
var cspFallback = map[string][]string{
	"worker-src":  {"child-src", "script-src", "default-src"},
	"script-src":  {"default-src"},
	"img-src":     {"default-src"},
	"connect-src": {"default-src"},
}

// addCSPSource adds one source to one directive of the policies in the header.
// A directive the policy does not have is written from the one the browser
// would fall back to, so adding a source never takes another away; with no
// fallback either, nothing is restricted and there is nothing to add.
func addCSPSource(hd http.Header, directive, source string) {
	all := hd.Values("Content-Security-Policy")
	if len(all) == 0 {
		return
	}
	// Two policies are both enforced, whether in two headers or in one with a
	// comma, so each of them has to let the source in.
	for i, line := range all {
		policies := strings.Split(line, ",")
		for j, p := range policies {
			policies[j] = addToPolicy(p, directive, source)
		}
		all[i] = strings.Join(policies, ",")
	}
	hd["Content-Security-Policy"] = all
}

func addToPolicy(policy, directive, source string) string {
	parts := strings.Split(policy, ";")
	find := func(name string) (int, []string) {
		for i, p := range parts {
			if f := strings.Fields(p); len(f) > 0 && strings.EqualFold(f[0], name) {
				return i, f[1:]
			}
		}
		return -1, nil
	}
	with := func(sources []string) string {
		keep := slices.DeleteFunc(slices.Clone(sources), func(s string) bool { return strings.EqualFold(s, "'none'") })
		if !slices.Contains(keep, source) {
			keep = append(keep, source)
		}
		return directive + " " + strings.Join(keep, " ")
	}
	if i, sources := find(directive); i >= 0 {
		lead := ""
		if strings.HasPrefix(parts[i], " ") {
			lead = " "
		}
		parts[i] = lead + with(sources)
		return strings.Join(parts, ";")
	}
	for _, name := range cspFallback[directive] {
		if i, sources := find(name); i >= 0 {
			return strings.TrimRight(policy, "; ") + "; " + with(sources)
		}
	}
	return policy
}
