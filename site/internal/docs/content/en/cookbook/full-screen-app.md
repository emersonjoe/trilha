---
title: A full-screen application page
description: A canvas over the whole window, with a module worker and WebAssembly, relaxing the security policy on that page alone.
---

A game, a map, a drawing board: one page of the site is an application, and the rest is still a
site. `examples/blog/app/tela` is the whole thing running.

## The page asks for what it uses

```go
func ArenaPage(c *trilha.Ctx) (h.Node, error) {
	c.CrossOriginIsolate() // only with SharedArrayBuffer
	c.AllowWasm()          // only with WebAssembly
	return c.Island("/game.js", ArenaProps{Worker: c.Asset("/sim.js"), Wasm: c.Asset("/sim.wasm")},
		h.Class("game"),
		h.Div(h.Class("game-fallback"),
			h.H1(h.Text("The arena")),
			h.P(h.Data("why", ""), h.Text("This page draws on a canvas and needs JavaScript."))),
		h.Canvas(h.Hidden()),
	), nil
}
```

The addresses of the worker and of the `.wasm` go in the props because only `c.Asset` knows their
version. A path written inside the `.js` is cached for an hour with no version, and an import map
does not reach a worker: after a deploy, the new page would talk to the old simulation.

## The worker has a policy of its own

```go
// ArenaConfig goes in app/setup.go, as Config.
func ArenaConfig(cfg *trilha.Config) {
	cfg.Workers = map[string]trilha.WorkerPolicy{"/sim.js": {Isolated: true, Wasm: true}}
}
```

Leave `Isolated` out and an isolated page fails with an `error` event that carries no message: it
is the first thing to check when a worker does not start.

## Over the whole window

The root layout wraps every page, frame included. Cover it:

```css
.game { position: fixed; inset: 0; z-index: 50; background: var(--background); }
.game canvas { display: block; width: 100%; height: 100%; }
```

When the frame should not be in the HTML at all, keep only the `<html>` document in
`app/layout.go` and move the header and footer to the layout of a group — `app/site-/layout.go`,
with the framed pages under `app/site-/` — so the game page stays outside it.

## The fallback is a screen, not a message

The children of the island are what appears before the module takes over, and what stays when it
cannot. Hide them only when the first frame is ready, and bring them back with the reason:

```js
const g = canvas.getContext("webgl2");
if (!g) return failed("Your browser has no graphics acceleration.");
sim.onerror = () => failed("The simulation did not start in this browser.");
```

## What dev shows

`trilha dev` prints in the terminal what the browser refused. For this page the lines are:

| The terminal says | What to do |
|---|---|
| `CSP refused script-src: wasm-eval` at the page | `c.AllowWasm()` in `Page` |
| `CSP refused script-src: wasm-eval` at the worker | `Wasm: true` in `Config.Workers` |
| `CSP refused worker-src: blob` | `c.AllowBlobWorkers()` |
| `CSP refused img-src: blob` or `connect-src: blob` | `c.AllowBlobImages()` |
| `COEP refused https://…` | serve that file from `public/`, or have the other origin send `Cross-Origin-Resource-Policy: cross-origin` |

## Isolation has a price

On an isolated page an image, a font or a script of another origin loads only if that origin
agreed. An analytics script or an avatar on a CDN stops working there. Isolate the page that needs
`SharedArrayBuffer`, not the site.
