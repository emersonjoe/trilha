# Changelog

Format based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); semantic
versioning. This file is written in English only.

## 0.181.2 — 2026-12-29

The runtime of the islands follows the version of Trilha (spec 209).

### Added

- `trilha ui <file>` writes that file of the kit alone.

### Fixed

- `trilha check` and `trilha audit` fail when `public/ui.island.js` is an untouched copy of another version
  than the one in `go.mod`, or does not know the `c.IslandAssets` a page uses. The island broke in the
  browser after an upgrade that passed every gate. **After an upgrade, run `trilha ui`.**
- The message of a kit file "modified locally" says that a missing header may be the reason, and how to
  replace that file.
- Cookbook: a `.glb` with its textures inside needs `c.AllowBlobImages()`.

## 0.181.1 — 2026-12-29

Two gates of `trilha check` passed without checking (spec 208).

### Security

- With `TRILHA_CHECK_VULN=1`, the `vuln` gate fails when the scan did not happen: `govulncheck` missing,
  without network, or broken. It answered `ok` or `skipped`. **A CI that sets the variable without
  installing the tool goes red with this version**, and was never scanning.
- The CI written by `trilha new` pins `govulncheck` 1.11.0: 1.1.4 crashes on Go 1.27.

### Fixed

- The `vuln` gate no longer fails on a vulnerability in code the project does not reach.
- The `gen` gate covers `public/islands.d.ts`, and `trilha build`, `dev`, `export`, `add` and `generate`
  write it together with `trilha_gen.go`.
- The first `trilha gen` of a project with an island and no `public/` left `trilha_gen.go` out of date.
- `trilha audit` without network says that the scan could not run, and not that it found something.

## 0.181.0 — 2026-12-29

### Added

- **`trilha.sources`** in `islands/package.json` names the files and folders outside `islands/` that the
  bundle comes from, so a change there makes it old (#338).

### Fixed

- A build script that leaves `islands/` without naming its sources is an error: `trilha check` passed and
  `trilha build` shipped the old bundle, in silence.
- `trilha islands build` asks for `islands/node_modules` only when `package.json` declares a dependency:
  with none, `npm install` does not make the folder.
- The reference of `c.Preload` says what Safari does with a `"fetch"` preload: it is not handed to the code
  that asks, so a large file still on its way is downloaded twice (#345).

## 0.180.0 — 2026-12-29

What the first game on `room` asked for (#340).

### Added

- **`room.Options.OnePerWho`**: joining again ends the older connection with `ErrReplaced` and takes its
  place, in a full room too.
- **`Member.Dropped()`** counts the messages a member lost, so a room that sends differences knows when to
  send the whole state.
- **`Room.LoopWith`** takes the knobs of `Loop`, `Skipped` among them, and keeps the metrics of the hub.

## 0.179.1 — 2026-12-29

### Fixed

- `c.Assets`, `c.IslandAssets` and the types of `island.asset` no longer list the `.gz` and `.br` copies
  that stand for another file, `.d.ts` files, nor the manifest of the files left out of the binary.

## 0.179.0 — 2026-12-29

One Go package on the server and in the browser (spec 205, #342).

### Added

- **A Go package in `wasm/<name>/` is compiled for the browser** by `trilha build` and `trilha dev`: a
  `.wasm`, a module that loads it and turns its exported functions into JavaScript ones, and their
  types. The server imports the same package. Standard library only, and the `wasm_exec.js` of the Go
  in use comes along.
- Numeric slices cross as typed arrays with one copy; structs cross as JSON; an error or a panic becomes
  an exception.
- **`trilha wasm test`** runs the tests of `wasm/` twice, here and compiled to WebAssembly under node, so
  a value that differs on one side fails.
- `trilha check` compiles these packages and holds the size of `//trilha:wasm maxGzipKB=N`.
- Cookbook: Go in the browser, with when not to use it; `examples/ilha-go`.

## 0.178.0 — 2026-12-29

Heavy files out of the binary, with the same addresses (spec 204, #346).

### Added

- **A folder of `public/` with an empty `.external` file stays out of the binary.** `trilha build`
  writes `public/assets.manifest.json` in its place, and `c.Asset`, `c.Assets` and `island.asset` go on
  giving versioned addresses.
- **`Config.AssetBases`** gives such a prefix, or any other, the address of a CDN in production. The
  default policy lets data in from there; scripts, styles and WebAssembly always come from the app.
- **`trilha assets push <dir|s3://bucket/prefix>`** sends what changed, with the media type and an
  immutable cache; `--check` fails when the destination lacks something.
- `trilha audit` warns when `public/` puts more than 50 MB in the binary, and about files over 4 MB
  that go out uncompressed.
- `blob.S3.CacheControl`.

## 0.177.0 — 2026-12-29

A page says what its document has, and development files stay home (spec 203, #347, #348).

### Added

- **`c.Head`, `c.Stylesheet`, `c.Meta`, `c.Canonical`, `c.BodyClass`, `c.BodyAttr`**: a page, or a
  layout inside the root, adds to the `<head>` and the `<body>` the root layout writes. The root
  layout changes nothing, whatever it is written in.
- **`c.Bare()`** sends a page without any layout, in a minimal document of its own: a game, an editor,
  a login. `trilha generate page /play --bare` writes the skeleton.
- `trilha gen` types a defined string that has constants as the list of its values
  (`"low" | "high"`), in this module and in the packages it imports.
- `trilha audit` warns about `.map`, `.ts`, `.tsx` and `.jsx` files in `public/`.

### Changed

- **Production does not serve `.d.ts` files.** `/islands.d.ts` told anyone the props of every island.
  `trilha build` also leaves them out of the binary.
- A props field typed with such constants no longer accepts any string in TypeScript.

## 0.176.0 — 2026-12-29

What an island loads besides its code: versioned, typed, compressed and on time (spec 202, #343,
#344, #345).

### Added

- **`c.IslandAssets("/models/**")` and `island.asset(path)`** give an island the versioned address of
  the files it fetches, and `island.assetURL` those of a file that refers to others (a `.gltf`, its
  `.bin` and textures). `c.Assets(patterns...)` gives the map to Go code. `trilha gen` types
  `island.asset` with the files that exist.
- **`c.Preload(file, as)`** writes a preload in `<head>` and in the `Link` header, and
  **`c.EarlyHints()`** sends it in a 103 over HTTP/2.
- **`trilha.IslandLazy`**: an island below the fold is downloaded and mounted when it comes near.
- **A file compressed beside the original** (`hero.glb.br`, `hero.glb.gz`) is served in its place. A
  `.gz` that does not match the original is ignored.
- `Config.StaticTypes` adds media types by extension.
- `trilha dev` logs a script that fetched a static file without its version.

### Changed

- **The page preloads the module of each island and its static imports.** Mark with `IslandLazy` the
  one that can wait.
- The media type of a static file comes from a table of the framework and not from the machine. It
  now knows `.glb`, `.gltf`, `.ktx2`, `.hdr`, `.exr`, audio, video and fonts; those the machine used
  to name otherwise may change.
- `.gltf`, `.glb` and `.bin` files go out compressed, and a compressed static file has a
  `Content-Length`.

Run `trilha ui` to update `public/ui.island.js`, and `trilha gen` for `public/islands.d.ts`.

## 0.175.0 — 2026-12-29

`ai/mcp` validates `Origin` in every protocol revision (spec 201, #332).

### Security

- **A page of another site can no longer open an MCP session.** The revisions with `initialize`
  (2025-03-26 to 2025-11-25) answered whatever `Origin` arrived; they now refuse a foreign one with
  403, as 2026-07-28 already did and the specification requires.

### Added

- `Server.AllowedOrigins`: other origins whose pages may call the server. An origin named by
  `Config.CORS` passes without being repeated there; a CORS `"*"` does not count.

### Changed

- A browser client on another origin that relied on CORS `"*"` now gets 403: name its origin. MCP
  hosts send no `Origin` and see no difference.
- The reference said the check stopped DNS rebinding. It does not; `Config.AllowedHosts` does.

## 0.174.0 — 2026-12-29

An island with an npm package inside, and still one binary (spec 200, #338).

### Added

- **`trilha islands build` runs your bundler.** With a `build` script in `islands/package.json`,
  whatever it writes to the folder in `TRILHA_OUT` becomes `public/islands/`. esbuild, Vite or
  another: Trilha brings none and chooses none. `trilha dev` follows it with the `watch` script.
- **`islands/bundle.lock`** records the sources and every file of the bundle, so `trilha check` and
  `islands build --check` tell an old or edited bundle without running JavaScript.
- `"trilha": {"maxGzipKB": 200}` in `islands/package.json` is a size budget per island, checked by
  `trilha check`.
- **`Config.ImportMap`** resolves the bare imports of the islands (`import … from "three"`) to a
  file of `trilha vendor`, with its version, or to another address.
- Cookbook: an npm package inside an island; `examples/ilha-empacotada` runs it with three.js.

### Changed

- `trilha build`, `dev` and `islands build` run the `build` script of `islands/package.json` when
  there is one. A project that already had that script for something else has to make it write to
  `TRILHA_OUT`, or rename it. `public/islands/` is replaced whole; the first build refuses to touch
  a folder that has files it did not write.

### Fixed

- The import map of a page with islands now sees imports as a minifier writes them:
  `import"./x.js"` and an `import()` between backticks. They were served without the version.

## 0.173.0 — 2026-12-29

Real time: a guarded WebSocket, rooms, and services that live with the app (spec 199, #339, #340).

### Added

- **`Ctx.Socket` guards the opening of a WebSocket and registers it.** Another origin is refused
  with 403 and an `origin` security event, `MaxPerKey` caps the connections of one person (429),
  `Socket.Allow` limits its messages, and `Check` is asked while the connection is open whether it
  may stay. The protocol is still a library of your app (`coder/websocket` or another): Trilha
  reads and writes no frame, as decided in #24.
- **Package `room`**: who is connected to the same thing. `Hub.Join`, `Broadcast`, `Presence`,
  bounded queues in both directions with a declared policy for the slow member, a `Run` per room
  that lives as long as it does, and `Loop`, a fixed-rate step that does not drift.
- **`App.Service(name, run)`** is a goroutine that lives with the process: started when the app
  starts serving, cancelled and waited for on the way out, and failing the readiness probe if it
  dies. `App.StartServices` is for an app mounted through `Handler` and for tests.
- `TestClient.WebSocket(path)` returns the address and headers a library's `Dial` takes.
- Metrics: `trilha_sockets_open`, `trilha_rooms_open`, `trilha_room_members`,
  `trilha_room_dropped_total`, `trilha_room_step_seconds`, `trilha_room_steps_skipped_total`.
- `examples/tempo-real`: a small game with two players at 30 steps a second.

### Changed

- On the way out the app closes its sockets with 1001 and stops its services before the
  `OnShutdown` hooks, with `Timeouts.Shutdown` for each part.
- `Timeouts.Shutdown: NoTimeout` waits without a deadline. It used to not wait at all.

## 0.172.0 — 2026-12-29

A full-screen application page: canvas, workers and WebAssembly (spec 198, #341).

### Added

- **`c.AllowWasm()`, `c.AllowBlobWorkers()`, `c.AllowBlobImages()` relax the Content-Security-Policy
  of one response**, over the default policy and over a `Security.CSP` of the app. A directive the
  policy lacks is written from the browser's own fallback, so nothing allowed before is lost.
- **`c.CrossOriginIsolate()`** sends COOP `same-origin` and COEP `require-corp` on one page, for
  `SharedArrayBuffer`. `Security.COEP` and `Security.CORP` do it for the whole site; empty, the
  default, sends neither.
- **`Config.Workers`** gives a worker script of `public/` its own policy (`Isolated`, `Wasm`). A
  worker inherits nothing from its page: without this an isolated page cannot start one, and a
  worker cannot compile WebAssembly even where the page can.
- `trilha dev` prints what an isolated page refused (`COEP refused …`), with the fix.
- Cookbook: a full-screen application page; `examples/blog/app/tela` runs it.

### Changed

- `.wasm`, `.js` and `.mjs` files are served as `application/wasm` and `text/javascript` whatever
  the machine's MIME table says.
- A link of a `ui.Navigate` region to a page that relaxed its policy loads it for real, and
  `ui.NavigateScript` renders nothing there: the policy belongs to the document, so a swap would
  carry it to the next page. Run `trilha ui` to update `public/ui.nav.js`.

## 0.171.0 — 2026-12-29

A page's own form in a test, and two fixes in the kit's stylesheet (spec 197, #335, #336, #337).

### Added

- **`TestClient.SubmitForm(res, sel, values)` submits the form the page really has** (#337): the
  fields its HTML carries, your values over them, its own `action`, `method` and `enctype`, and no
  `X-CSRF-Token` header. `PostForm` sends the token by header, so a form without
  `trilha.CSRFInput(c)` passed the test and answered 403 to every click. A value for a field the
  form does not have stops the test. `WithFormCSRF()` is the same rule for a body you write.

### Fixed

- **The header is no longer pink over a warm, low-chroma background** (#335). `ui.css` mixed
  colours with `transparent` in oklch, where a low-chroma colour loses its hue and is drawn at
  hue 0. All 23 of those mixes are in srgb now, which with `transparent` is the same colour with
  another alpha — hovers and tinted borders had the same defect, less visibly.
- **`hidden` hides an element of any class** (#336). About thirty kit classes declare `display`
  and beat the browser's own rule; two had a patch each. One rule covers them all, and classes of
  the app too. `hidden="until-found"` is left to the browser. An app that relied on a kit class
  showing an element marked `hidden` has to drop the attribute.
- Assertions on a page read every HTML entity in an attribute, not only six of them.

Run `trilha ui` to update `public/ui.css`.
## 0.170.0 — 2026-12-29

The documentation of the installed version in the binary, and an MCP endpoint on `trilha dev`
(spec 195, roadmap item B4).

### Added

- **`trilha docs [topic|words] [--lang en|pt]`** prints the documentation of this version,
  embedded in the CLI (every page of the site, English and Portuguese, about 2 MB of binary):
  the index, one page as Markdown by slug or path, or the pages that mention some words. A slug
  that names two pages answers their paths and exits 1. No network.
- **`trilha mcp` offers `search_docs` and `get_page`** over the same pages, so an agent reads
  the documentation of the release it compiles against. The page the tool answers is byte for
  byte what `trilha docs` prints (end-to-end test).
- **`trilha dev` serves MCP on `/_trilha/mcp`** (Streamable HTTP, 2026-07-28 and 2025-03-26):
  `list_routes` (the route inspector's data; with `path`, who serves it), `get_errors` (the
  current build failure and the last 50 build failures, panics, `level=ERROR` records and
  browser reports), `get_logs` (the last lines printed, at most 500), `search_docs` and
  `get_page`. It answers this machine only — a non-loopback peer, a non-loopback `Host` (DNS
  rebinding) or a foreign `Origin` gets `403`, also when `--addr :3000` or a container opens
  the app — reads no environment and no secret, and blanks values that look like secrets in
  what it returns. It lives in the supervisor, so `trilha build` output has no such endpoint.
- `site/manual`: the package that gives code outside the site the embedded pages (`Pages`,
  `Find`, `Search`, `Tools`).

### Fixed

- **Site: the Shell demo in the UI kit chapter no longer links to a page that does not exist.**
  Its sample nav item had the relative link `documents` (`documentos` in pt-BR), which on the
  published site resolved to `/learn/ui-kit/documents` and answered "This trail does not exist".
  The item is an in-page anchor now and still shows as the current one. `TestNoRelativeLinks`
  holds every page of the site to absolute links, anchors or another scheme.

## 0.169.1 — 2026-12-18

Flaky test fixed at the cause (spec 196); no runtime change.

### Fixed

- **`TestRunWithToolsInParallel` measured parallelism with the clock.** It failed CI on a loaded
  runner (`test (1.25)` on v0.168.2) with the tool calls running in parallel, because its 55 ms
  ceiling also covered two HTTP round trips to the fake model. It now proves that the three calls
  were in flight together; it fails when they are made serial, and passed 300 of 300 under the
  load that failed the old one 10 times.


## 0.169.0 — 2026-12-18

MCP 2026-07-28 in `ai/mcp` (spec 194, #331).

### Added

- **The MCP server speaks revision 2026-07-28 next to 2025-11-25, 2025-06-18 and 2025-03-26.**
  A request whose `_meta` carries the protocol version and client capabilities (or
  `server/discover`) is served statelessly — no `initialize`, no `Mcp-Session-Id` — with
  `server/discover`, `tools/list` and `tools/call`, `resultType` on every result, `serverInfo` in
  `_meta` and caching hints (`private`, `ttlMs: 0` when the tools depend on the caller, as with
  `FromRoutes`). Over Streamable HTTP the mirrored headers (`MCP-Protocol-Version`, `Mcp-Method`,
  `Mcp-Name`, `Mcp-Param-*` from `x-mcp-header`) must match the body, or `400` with `-32020`
  before any tool runs; an `Origin` naming another host is `403`. `trilha mcp` gets the same over
  stdio. `mcp.SupportedVersions()` lists the revisions.

### Changed

- `initialize` now answers the revision the client asked for when it is one of the three older
  ones, and `2025-11-25` otherwise (it answered `2025-03-26` to everyone). Answers to a
  `2025-03-26` client are byte for byte the same. A session request whose `MCP-Protocol-Version`
  names a revision the server does not speak is `400`.

### Known gaps

- `Origin` is not validated on the `initialize`-based path (#332). The `Client` still dials with
  `initialize` and `2025-03-26`.

## 0.168.2 — 2026-12-18

Flaky test fixed at the cause (spec 193, #329); no runtime change.

### Fixed

- **`TestTarefaRodaForaDaRequisicao` waited for the wrong signal** (#329). It waited for the
  document to become `pronto` and then expected the task fragment to say `Trilha-Poll: stop`, but
  the example's handler marks the document, emits the webhook and only then returns, and the task
  engine records `done` after that. The test now waits for the task to end in the engine. Proven by
  widening that window locally: the old test failed with the CI message, the new one passed.

### Changed

- `actions/setup-go` 7.0.0 → 7.1.0 (pinned by SHA) in the repository workflows (#328) and in the
  `ci.yml` that `trilha new` writes.
- Site: the hands-on Cloud chapter follows trilha-cloud 0.24.0 — runner v0.8.0 pinned, the sandbox
  has no network by default, the policy lives in the project's own agent manifest (`allow:`), what
  the register dialog and the run details show, and the 403 a project gets until it lists its
  destinations (en, pt-BR).

## 0.168.1 — 2026-12-17

Security documentation (spec 192); no runtime change.

### Added

- **`SECURITY-MODEL.md` maps OWASP Top 10:2025 (A01 to A10) and the OWASP Top 10 for Agentic
  Applications 2026** (what touches `ai`, `ai/mcp` and `trilha mcp`) to the control in the
  code, the test or file that shows it, and what the framework does not cover. English and
  pt-BR.
- **Guide "Leaving Next.js after React2Shell"** (cookbook, `/pt` too): CVE-2025-55182 and
  CVE-2025-29927 from the vendors' own write-ups, and what the Trilha source shows about the
  same classes.
- Two regression tests pin those claims: `TestNoRequestHeaderSkipsTheMiddleware` and
  `TestNoPayloadDrivenDeserializationPackages`.

## 0.168.0 — 2026-12-17

Supply chain (spec 191, OWASP Top 10:2025 A03).

### Added

- **`trilha new` writes `.github/workflows/ci.yml` and `.github/dependabot.yml`.** The workflow
  runs `go mod verify`, `go vet`, `go test`, `trilha gen --check` and `govulncheck` (pinned) on
  the newest patched Go; both Actions are pinned to a commit SHA, the token is `contents: read`
  and the checkout keeps no credentials. Dependabot watches `gomod` and `github-actions` weekly.
  The files are yours after creation; `go` in `go.mod` is still `1.22`.
- **Releases carry a CycloneDX SBOM.** `scripts/release.sh` runs `go mod verify` in every module
  (root, `otel`, `sqltest`, `uitest`, `bench`) before it writes anything to the remote, and
  attaches one `*.cdx.json` per module to the GitHub release. `scripts/sbom` builds it from
  `go list -m -json all` with the standard library only.
- The release tag is signed (`git tag -s`) only when `user.signingkey` is already configured;
  otherwise it stays annotated and the script says so.

## 0.167.1 — 2026-12-17

Housekeeping after block A (spec 190); no code behaviour changes.

### Changed

- `ROADMAP.md` marks block A as delivered (0.163.0 to 0.167.0).
- Recorded why the `ui.css` copies under `bench/agent/apps/` are not regenerated with the kit:
  they are the frozen starting apps of the agent ruler, so a kit change would move the baseline
  being measured.

## 0.167.0 — 2026-12-16

The cause of a refused login reaches the app (spec 189, #323).

### Added

- **`trilha.HTTPError.Err` and `Unwrap`.** An `HTTPError` can wrap the cause behind its status;
  `errors.Unwrap`, `errors.Is` and `errors.As` reach it from `error.go` or a middleware. It is
  never sent to the client and is not part of `Error()`, so the message the browser reads
  stays the one the app wrote.

### Changed

- **`auth.Callback` wraps why it refused.** Every refusal — state, PKCE, a code the provider
  rejects, `access_denied`, the ID token — is still the 401 "could not authenticate" on the
  screen, and now carries the cause in `Err`. An app that wanted to tell a missing
  `redirect_uri` from an expired login no longer needs a `RoundTripper` on the token endpoint.

## 0.166.0 — 2026-12-16

December maintenance: every module under Dependabot, the CI on the Go releases that still get
fixes, and the kit's link reset stops overriding the app (spec 188, #327).

### Fixed

- **The kit's base rule for links has specificity zero** (#327). `.ui-body a:not(.ui-btn)`
  weighed (0,2,1), so it beat any colour an app gave a link with one or two classes —
  `.chip.is-active { color: … }` — whatever the order of the sheets, and an active chip came
  out in the colour of its own background. It is now `:where(.ui-body a:not(.ui-btn))`: a
  reset the app overrides, with `ui-btn` still left out. A visible consequence: the kit's own
  link rules of one class (`.ui-nav a`, `.ui-md a`) now apply instead of being flattened to the
  page's ink.

### Changed

- **CI also runs the root module on Go 1.26 and 1.27**, next to the 1.22 floor job and 1.25;
  the auxiliary jobs (Windows, UI, SQL, security, fuzz, bench, pages) moved from 1.25 to 1.26.
  The `go` directive of the root module and of the scaffold stays at 1.22: raising the floor is
  a decision of its own.
- **The Docker recipe builds on `golang:1.26`** instead of `golang:1.22`, and says the `go`
  line of `go.mod` is the language floor, not the toolchain that compiles.
- **Dependabot watches `otel/` (weekly), `sqltest/`, `uitest/` and `bench/`** besides the root
  module and the Actions. The `otel/` advisories of 0.163.0 came from a module it never looked at.
- **`sqltest/` runs on `modernc.org/sqlite` 1.64.0** (from 1.34.5), which puts that module on
  Go 1.26; **`uitest/` on playwright-go 0.6401.0**. Neither reaches the framework or an app.

## 0.165.0 — 2026-12-16

The bare CSRF cookie is no longer read over HTTPS (spec 187, #324).

### Removed

- **Over HTTPS, `trilha_csrf` without the prefix is not read.** 0.164.0 kept it for a request
  with no `__Host-trilha_csrf` yet, so a form opened before the deploy would not answer 403.
  That window also left a visitor who had loaded no page since the deploy as exposed to a
  planted value as before. A request carrying only the bare cookie now answers 403; the form
  has to be loaded again. Over plain HTTP, and under a cookie name you set, nothing changes.

## 0.164.1 — 2026-11-01

`trilha dev` stays on this machine by default (spec 186, #318).

### Security

- **`trilha dev` listens on `127.0.0.1:3000` by default.** It used `:3000`, every
  interface, and its port serves what production hides — error pages with source, the
  compile error with code, the route inspector, `/_trilha/report` and the app with its
  development data — to anyone on the same café or coworking network. `--addr :3000` still
  opens it on purpose (a phone on the same Wi-Fi, a VM) and now prints what that exposes.
  Inside a container (`/.dockerenv`, `/run/.containerenv`, `KUBERNETES_SERVICE_HOST`), with
  no `--addr`, the default stays `:3000` so the published port reaches it, and the CLI says
  so.

## 0.164.0 — 2026-11-01

The CSRF cookie a subdomain cannot plant (spec 185, #317).

### Security

- **Over HTTPS the CSRF cookie is `__Host-trilha_csrf`** (new constant `CSRFHostCookie`),
  sent `Secure`, `Path=/` and without `Domain`. Without the prefix a sibling subdomain (a
  third-party `blog.example.com`, a deploy preview) or a plain-HTTP response before HSTS could
  plant `trilha_csrf=<a value it knows>`, and the double-submit check would accept a forged
  form built on it; `SameSite=Lax` does not help, a subdomain is same-site. Plain HTTP in
  development keeps `trilha_csrf`, and a name set in `Config.CSRF.Cookie` is kept as written.
- **A bare `trilha_csrf` is never adopted as the secret of an HTTPS page.** The first page
  after the deploy mints a `__Host-` cookie of its own.

### Deprecated

- **Reading the bare `trilha_csrf` over HTTPS.** In 0.164 a request with no `__Host-` cookie
  yet is still checked against it, so a form opened before the deploy does not answer 403.
  It is removed in 0.165.0.

### Changed

- `TestClient` and `PageSnapshot` follow the target's scheme: over `https://` the CSRF cookie
  is the `__Host-` one.

## 0.163.0 — 2026-11-01

The optional `otel` module drops its known vulnerabilities (spec 184, #321).

### Security

- **`otel/` dependencies updated past their advisories**: OpenTelemetry 1.28.0 → 1.45.0,
  gRPC 1.64.0 → 1.83.2 (CVE-2026-33186, critical), `golang.org/x/net` 0.26.0 → 0.62.0 (four
  reachable HTTP/2 advisories), `x/text` and `x/sys`. `sqltest/` moves `x/sys` to 0.44.0.
- **`make security` scans `otel/` too.** `govulncheck ./...` at the root never entered the
  nested module, which is how these went unnoticed.
- **`otel/` goes on to OpenTelemetry 1.48.0** (gRPC 1.85.0): 1.45.0 had three newer advisories
  (baggage parsing, `AttributeValueLengthLimit` bypass), fixed in 1.47.0.
- **The security gate runs on Go 1.26.12** instead of 1.26.10: six standard-library advisories
  (GO-2026-7052, 7051, 7049, 7039, 7037, 6859) were fixed there and made `make security` fail.

### Changed

- **The `otel` module needs Go 1.26.** The `x/net` fixes exist only there; the framework
  itself still builds with Go 1.22. CI runs `otel/` in its own Go 1.26 job.

### Fixed

- **An `Endpoint` without a path posts to `/v1/traces`.** The new SDK takes the URL path as
  written, so `http://collector:4318` would have posted to `/` and lost every span; a path
  you write is still used as is.
- **`service.name` survives the SDK's semconv schema.** The service resource is now
  schemaless, so merging it with the SDK default no longer fails and falls back to
  `unknown_service`.

## 0.162.1 — 2026-10-26

The upstream gets the scheme the app sees (spec 183, #316).

### Fixed

- **`Config.Upstreams` forwards `X-Forwarded-Proto: https` behind a proxy that ended the TLS.**
  `SetXForwarded` reads only the direct TLS state, so behind Traefik, Caddy or nginx the
  upstream always got `http` while the app itself (`TrustedProxies` + `X-Forwarded-Proto`) knew
  it was `https` — an upstream deciding `Secure` cookies, absolute URLs or redirects from that
  header treated the request as plain HTTP. The header is still heard only from a trusted
  proxy.

## 0.162.0 — 2026-10-25

Security review against the October 2026 PHP and Node.js incidents (spec 182), and `c.Asset`
for apps served by `Mounts` (#313).

### Security

- **Multipart temporary files are removed when the request ends.** An upload over
  `MaxFormMemory` spills to a temporary file; net/http removes those only for the request it
  handed out, and the `Ctx` parses its own copy, so each one stayed on disk for good — a disk
  filled by uploads (the resource-exhaustion class of PHP's CVE-2026-109618).
- **Webhooks check the address again as they dial**, against the IP actually connected: a name
  that resolved to the partner when checked and to `169.254.169.254` when the client resolved
  it again (DNS rebinding) got through. The class of Node.js' CVE-2026-105482/106069, where the
  guard and the dial saw different addresses. Behind `HTTPS_PROXY` the proxy is the egress
  control and only the check by name runs; a client passed in `Options.HTTP` gets no dial check.
- **`ValidateExternalURL` (Connections) reads every IPv4 spelling as an address**: `127.1`,
  `0x7f.0.0.1` and `0177.0.0.1` passed in production and the system resolver dials them as
  loopback (Node.js CVE-2026-106072); IPv4-mapped IPv6 and CGNAT `100.64.0.0/10` (Alibaba
  Cloud's metadata at `100.100.100.200`) are private too, as the webhook check already had it.
- **`Redirect` refuses a control character anywhere in the path**: browsers drop tab, CR and
  LF before parsing, so `c.Redirect(c.Query("next"))` with `/%09/evil.example` went to
  `//evil.example` — an open redirect, confirmed in Chromium.
- **`ClientIP` reads every `X-Forwarded-For` line**: a proxy that appends its own line instead
  of extending the first (HAProxy `option forwardfor`) left the client-chosen address in front,
  and with it the rate limit, the link brute-force guard and the audit trail.
- **`Config.RateLimit` covers `Config.Upstreams`**: a login behind the upstream was the one
  door with no per-client limit.
- **CSV export neutralises formulas**: a text cell starting with `=`, `+`, `-`, `@`, tab or CR
  goes out behind an apostrophe, and `BindCSV` removes it on the way in.
- **The caller's `X-Request-ID` is kept only when it looks like one** (up to 128 of
  `A-Za-z0-9._:-`); anything else is replaced by a fresh id instead of reaching every log line,
  the problem+json and the upstream.

- The security gate (`make security`) runs on Go 1.26.10 instead of 1.26.9: `govulncheck` reports
  GO-2026-6809 (compromised intermediate certificates distrusted in `crypto/x509`), reached through
  `dev.Run` → `http.Server.Serve`, fixed in 1.26.10. An explicit toolchain upgrade, as
  `SECURITY-BASELINE.md` asks; the runtime keeps its zero dependencies.

### Fixed

- **`c.Asset` versions a file served by `Mounts`** (#313): with `Config.Public` nil it returned
  the path unversioned, so an app serving everything by `Mounts` could not get
  `?v=<hash>` and the `immutable` cache `serveStatic` already gives it. An app with neither
  `Mounts` nor `Public` still gets the path back silently; the warning for a missing file is in
  English now and names both.

### Changed

- `DEMANDA-PARTIU.md`, the Partiu adoption report, moved from the repository root to
  `docs/decisions/`, where adoption reports and decision records now live; the README links
  follow. The maintainer's unpublished working notes that sat beside it moved to the same
  folder and stay out of the repository.
- README: the CLI has been published since 0.1.0, so the "not published yet" tip became what it
  is for — trying an unreleased build with `--trilha-dir`.
- The hands-on cloud chapter says up front that trilha-cloud is private and what runs without
  it, counts the ten `check` gates instead of six, and its MVP table keeps under "Later" only
  what has not shipped (billing and plans, autoscaling, remote sandboxes, other Git providers,
  MFA, runner-signed evidence verified by the cloud, Postgres high availability).
- Spec hygiene: `scripts/spec-status.sh` (`make spec-status`) lists every spec whose status
  disagrees with the tags — missing, `Draft`/`Rascunho`, or "Pronta para release" for a version
  already tagged — and the specs it flagged gained `Entregue (X.Y.Z)`.

## 0.161.0 — 2026-10-19

Size limits a commit has to pass in a project developed with agents (spec 181, #314).

### Added

- **`trilha precommit [--all]`** — checks the staged files, read from the index: no file over
  5,000 tokens (bytes/4), no source file over 500 lines. Tests, docs, CSS and Markdown have no
  line limit; lockfiles, `vendor/`, `node_modules/`, binaries, goldens and generated files (a
  `Code generated ... DO NOT EDIT.` header, the framework's stamped files, `linguist-generated`
  in `.gitattributes`) are not checked. The message lists each file with its count and says how
  to split it. `--all` checks every tracked file.
- **`trilha hooks [--force]`** — writes `.githooks/pre-commit`, which runs `trilha precommit`,
  and points `core.hooksPath` at it (left alone when it already points elsewhere).

### Changed

- `trilha agents` installs the hook, and `trilha new --agents` writes it; `AGENTS.md` and the
  `trilha-quality` skill state the limits and ask the agent to split a file before finishing
  when its change takes it over.

## 0.160.0 — 2026-10-18

Island props typed by the type of the expression (spec 180, #303).

### Changed

- **`trilha gen` types island props by the expression's type**: a variable, `&x`, a `var`
  declaration, a parameter, a conversion or a function of the app that returns the struct —
  not only a literal in the call — so one props struct can feed several islands. The note for
  what it cannot read says which forms are read.

## 0.159.0 — 2026-10-18

The rules of how code is written, in the project an agent edits (spec 179, #310).

### Added

- **`trilha agents` writes the quality skill** —
  `.claude/skills/trilha-quality/SKILL.md`, in English or Portuguese: the checklist of ten
  rules with the Trilha API behind each one and what to grep for — renders, lazy loading,
  requests and caching, queries and N+1, images, fonts and scripts, design patterns where they
  remove code, clean code, reuse, review for size and readability, and security by OWASP ASVS
  5.0 level 2, Top 10:2025 and NIST SSDF 1.1. Claude Code loads it as the `trilha-quality`
  skill; `AGENTS.md` links it for any other agent. Like `AGENTS.md` it is stamped (inside its
  front matter), refreshed when untouched and refused without `--force` when edited.
- `AGENTS.md` gains the section **How code is written here**: the ten rules, one line each.

## 0.158.0 — 2026-10-18

A performance pass over renders, bundle, caching, queries and images, and three correctness
fixes in `cache.Do` found on the way (spec 178, #309).

### Added

- **`ui.combo.js`** — the combobox's behavior is a file of its own in `ui.Files`. `ui.js`
  loads it the first time a page, or a fragment swapped into it, has a `[data-ui-combo]`, from
  the versioned URL `ui.Head` writes in `data-ui-combo-js`. Run `trilha ui` to get it; a
  project that keeps its current `ui.js` keeps the combobox inside it.
- Recipe **billing**: `Store.PaginaAssinaturas(ctx, Filtro)` — the subscriptions screen reads
  one page filtered, counted and cut by the store, and `migrations/0101_billing_indexes.sql`
  indexes what the screens filter and order by.
- `uitest`: scenarios `TestUIChatStreamsWithoutLayoutPerToken`, `TestUIIslandsShareOneObserver`
  and `TestUIComboboxLoadsOnDemand`.

### Changed

- **Rendering allocates less**: an `h` tree renders into a writer with no allocation, and a
  page reuses a pooled buffer and writes its envelope separately instead of copying the whole
  document (`bench/` page: 30 KB / 500 allocations → 17 KB / 303).
- **`ui.Chat` streams without a layout per token**, and **islands share one
  `MutationObserver`**.
- **`trilha.SearchMemory`** folds a document once, when it is put, and finds it by id: a search
  over 1,000 documents went from 27 ms to 0.4 ms, and putting 20,000 from 1.2 s to 23 ms.
- `ui.Avatar`'s image loads lazily and decodes asynchronously.
- Docs and `examples/blog` no longer recommend an `immutable` `StaticCacheControl`: the URL
  with the right `?v=` is immutable already, and the field is for files asked without it.

### Fixed

- **`cache.Do` after a panicking `fn`** no longer hangs every later call on that key: waiters
  get an error and the panic goes on to the caller. `cache.Once` likewise.
- **`cache.Do` no longer caches what `fn` read before an `Invalidate`, `Delete` or `Clear`**
  that landed while it ran.
- **`cache.Do` waiters** stop when their own context ends, and ask again when only the leader's
  request was cancelled instead of failing with its `context.Canceled`.
- **`Vary` accumulates**: `Trilha-Fragment` no longer overwrites the `Origin` that CORS added
  (a shared cache could serve one origin's `Access-Control-Allow-Origin` to another).

## 0.157.0 — 2026-10-18

Faster delivery: text responses are gzipped by the runtime, a poll that brings back the same
fragment leaves it alone, and upstreams keep a connection pool sized for one busy API
(spec 177, #305–#307).

### Added

- **`Config.Compression`** — gzip for text responses (HTML, fragments, JSON, CSS, JavaScript,
  SVG) to clients that accept it, on by default (`Compression{Disabled: true}` turns it off;
  `MinSize` defaults to 1 KiB). Never compressed: `text/event-stream`, responses that already
  carry `Content-Encoding`, already-compressed types, `HEAD`, 1xx/204/206/304, `Range`
  requests. Compressed answers add `Vary: Accept-Encoding` and weaken a strong `ETag`;
  versioned static files are compressed once per version and served from memory (#305).
- **`trilha.UpstreamTransport()`** — the shared transport an `Upstream` uses without a
  `Transport` of its own: `http.DefaultTransport` cloned with 64 idle connections per host
  instead of 2. Give it to the app's own API client too (#307).
- `uitest`: scenario `TestUIPollKeepsUnchangedFragment`.

### Changed

- **`c.CSRFToken()` returns a masked token**, different in every response (`m.` + a one-time
  pad followed by the cookie's secret XORed with it), so a compressed page does not repeat the
  secret for BREACH to read. The check unmasks before comparing and still accepts the bare
  cookie value. Code that compared `CSRFToken()` with the cookie should compare the cookie
  with what the check accepts instead (#305).
- **`ui.Poll` / `ui.Live` / `ui.Defer` leave a fragment alone when it came back the same**
  (nonce and masked token aside): no re-layout, islands keep their state, scroll and
  selection stay (#306).

### Fixed

- **An island inside a polled, live or deferred fragment is mounted again after the
  fragment is replaced.** `ui.live.js` announces the swap with `trilha:hydrate`, which
  `ui.island.js` did not listen to: the island stayed on its fallback for good (#306).

## 0.156.0 — 2026-10-10

Islands that grow: a post that redirects navigates, routes called with the browser's cookies
check CSRF, relative imports are versioned, `islands.d.ts` follows types into other packages,
and islands can be written in TypeScript (spec 176, #298–#302).

### Added

- **`trilha islands build [--check]`** — compiles `islands/*.ts` into `public/` with the
  project's own `tsc` (`TRILHA_TSC`, `node_modules/.bin/tsc` or the `PATH`), configured by
  `islands/tsconfig.json`, with `--noEmitOnError`. Every `.js` and `.d.ts` it writes carries a
  `Code generated` banner; source maps are shifted by it and point at the source from
  `public/`. The output is committed; `--check` compiles elsewhere and fails on a file that
  differs, is missing, or carries the banner after its source is gone. `trilha check` gains the
  `islands` gate, skipped without `islands/tsconfig.json` (#301).
- **Import map for island modules** — a page with islands carries a
  `<script type="importmap">` (with the CSP nonce) that maps every module of `public/` the
  islands reach through `./`, `../` or `/` imports to its `?v=` URL, so a deploy that changes
  only an imported file is not served from the cache (#298).
- **`islands.d.ts` follows types into other packages of the module** — `[]api.Card` gets
  `Card` and its fields; a type from outside the module is `unknown`, and `trilha gen` names
  the field and the module (#299).
- `uitest`: scenarios `TestUIIslandImportIsVersioned` and `TestUIIslandPostRedirects`.

### Changed

- **A `route.go` request with the browser's cookies and no `Authorization` needs the CSRF
  token**, like a page's POST (#300). Bearer clients and requests with no cookie (webhooks)
  are still exempt, and `trilha.RequireCSRF` in a `MiddlewarePOST` is no longer needed for an
  island. A client that calls an API with cookies on purpose sends `X-CSRF-Token` (the value of
  the CSRF cookie) or an `Authorization` header.
- **`c.Redirect` answering an island answers `204` + `Trilha-Location`**: the runtime sends
  `Trilha-Island: 1`, and `island.post` navigates instead of receiving the destination's HTML
  from a followed `303`. The flash waits in the cookie for that page (#302).

### Security

- `make security` scans with `go1.26.9`: the standard library advisories published after
  0.155.1 (among them GO-2026-6599 in `html/template`) have no fix on the 1.25 line. Build
  and deploy your app with Go 1.26.9 or later; `go.mod` still says `go 1.22`.

## 0.155.1 — 2026-10-06

### Fixed

- **`uitest`**: the second attempt of a scenario relaunches the browser, as spec 164 promised,
  instead of only opening a fresh context — a browser process left stuck by the first attempt
  failed the second too (the `ui (firefox)` job of 0.154.0). `Navigate` waits for the document
  and then `readyState === "complete"`, and a page that never gets there reports the resources
  still loading instead of "nothing happened in 30s" (spec 175).

## 0.155.0 — 2026-10-06

A side panel that loads on demand and stays open while the page navigates, and dialogs that
load their body (spec 174, #296).

### Added

- **`ui.Sheet(c, id, ui.SheetOpts{...}, children...)`** — a panel at the end, start or bottom
  edge: an `<aside role="complementary">` beside the page, or a `<dialog>` with `Modal`. A link
  marked **`ui.SheetOpen(id)`** opens it and asks its own address for the fragment
  `<id>-body` (**`ui.SheetBody`**), with the kit's pending marks and redirect handling; another
  link swaps only the body. Put it in the layout, outside the `ui.Navigate` region, and it stays
  open — with its `ui.Preview` frame — while the region navigates. Focus goes to its title;
  Escape, **`ui.SheetClose`** or Back (with `Push`) close it, empty it and return the focus to
  the link, whose `aria-expanded` follows. On a phone it covers the screen and closes the
  shell's drawer. `Open` renders it open for a direct link. Load **`ui.SheetScript(c)`**; the
  behavior is the new kit file `ui.sheet.js`, which `trilha ui --js` writes.
- **`ui.DialogTrigger` with `h.Href` is a link**, and with `ui.Swap` on the dialog's body it
  opens the dialog and loads the body without touching the address.
- `examples/blog`: the app area opens a post beside the list.
- `uitest`: `Session.Viewport(w, h)`.

### Changed

- `ui.css` budget 42 KB. Client navigation and prefetch leave panel and dialog links alone.

## 0.154.0 — 2026-10-06

Prefetch on intent for client navigation (spec 173, #295).

### Added

- **`ui.Prefetch()`**, on a `ui.Navigate` region or one link, asks for the next page when the
  pointer rests on a link for 80 ms, the keyboard's focus reaches it, or a finger touches it;
  the click uses that answer (in flight or landed) instead of asking again. Never by viewport,
  on another origin, a download, a `ui.NoNavigate` link, or with data saver or 2G. Kept 10 s
  (**`ui.PrefetchTTL(ms)`**), eight at most; a redirect or a non-200 is not kept.
  **`ui.NoPrefetch()`** keeps a link out. `trilha:swap` carries `detail.prefetched`.
- **`c.IsPrefetch()`**: the GET is a prefetch (`Purpose: prefetch` from the kit — `fetch`
  cannot send a `Sec-` header — or the browser's `Sec-Purpose`). Skip read side effects that may
  be skipped; a reading that must always be recorded (an access log) keeps its links out with
  `ui.NoPrefetch`, because the click does not ask again.
- **`uitest`**: `Session.Hover`, `Session.Sweep` (a pointer passing by), and `WaitJS` awaits a
  Promise, so a condition may ask the server.

## 0.153.0 — 2026-10-06

The rest of the screen stops reloading: redirects are followed in place, forms inside a
client-navigation region navigate in place, and the server can say which address a fragment
drew (spec 172, #291, #292, #293).

### Added

- **Redirects followed in place** (#291). On a page with a `ui.Navigate` region, a `ui.Swap` or
  `ui.UploadTo` form whose route answers `c.Flash` + `c.Redirect` swaps the destination into the
  region, puts its address in the bar and shows the message in a toast, once; Back never posts
  again. Elsewhere `ui.Follow()` turns it on and `ui.NoFollow()` off. The kit sends
  `Trilha-Follow: 1`, and the server then puts the flash in `Trilha-Flash` instead of a cookie.
- **`trilha.RedirectReload` / `c.RedirectReload`** (#291): `Redirect` for a destination with
  another frame (login, logout, organization) — a 303 without JavaScript, a real load with it
  (`Trilha-Reload: 1`).
- **Forms inside a `ui.Navigate` region navigate in place** (#292): a `GET` is a new address
  with Back to the previous filter; a `POST` is sent as the browser would, its 303 followed and
  swapped in with the destination's flashes as toasts, its 422 page swapped in with the focus on
  the invalid field. Not HTML, a download or another frame loads for real. `ui.NoNavigate()` on
  a form keeps it out. A link to an address that redirects is one `GET`, with its message.
- **`c.PushURL(path)` and `c.ReplaceURL(path)`** (#293) on a fragment answer declare the address
  that rebuilds what it drew (`Trilha-Push-Url`, `Trilha-Replace-Url`); `ReplaceURL("")` leaves
  the bar alone. A path of this site, like `Redirect`; nothing on a full page.
- **`ui.PushHistory()`** (#293): a `GET` form with `ui.Swap` adds an entry per search.

### Changed

- A message that has to cross a real navigation started by the client waits in
  `sessionStorage` and is shown once by the page that loads.

### Fixed

- Back to the first entry of a page whose `ui.Swap` link pushed an address did not rebuild it:
  the entry being left had no state.
- `ui.UploadTo` ignored the `Trilha-Flash` of a swapped answer.
- CI on Go 1.25 failed in `bench/` (`TestMeasureSeries`): files written within a few
  milliseconds of the start were not counted, because the kernel stamps them with a coarse
  clock. They are now compared by stamps taken before and after.

## 0.152.0 — 2026-10-06

Client navigation that keeps the page alive, agrees with the address bar and talks to screen
readers (spec 171, #290, #294, #297).

### Added

- **Scripts that a swap brings run** (#290), on both paths (`ui.Swap` and `ui.Navigate`): each
  same-origin `<script src>` once per URL per document, so an island, `ui.LiveScript` with
  `ui.Defer`/`ui.Poll`, or a file of the app placed inside the region works after a client
  navigation. Inline scripts from a response never run. `window.ui.activate(root)` exposes it.
- **`trilha:before-swap`** (#290) fires on `document` with `detail.target` (still connected),
  `detail.id` and, for a navigation, `detail.url` — where a page script takes down its timers
  and listeners.
- **Route announcer** (#297): after a client navigation, and on Back/Forward, a visually hidden
  `#trilha-route-announcer` (`aria-live="assertive"`) reads the new title.
  **`ui.NavigateFocus(mode)`** picks where the focus goes: `"h1"` (default), `"region"`,
  `"none"`.

### Changed

- **The focus after `ui.Navigate` goes to the region's first `h1`**, not the region (#297).
  `ui.NavigateFocus("region")` keeps the old behavior.
- **A newer read wins** (#294): a second `GET` on a target aborts the first instead of being
  dropped while its URL was pushed; a write still never goes out twice. Only a request that
  swapped touches the history, and the waiting marks stay on until the last request lands.

### Fixed

- Clicking "2" then "3" on a slow `ui.Swap` pager showed page 2 with `?p=3` in the bar (#294).
- A click on a `ui.Navigate` link aborted by a newer one still pushed a history entry.

## 0.151.0 — 2026-10-05

The browser tests run in Chromium, Firefox and WebKit, and every scenario is a documented test
case (spec 170).

### Changed

- **`uitest` drives Playwright instead of chromedp.** `Session` is unchanged; `UITEST_BROWSERS`
  picks `chromium` (default), a list such as `firefox,webkit`, or `all`, and `RunWith` runs the
  scenario in each one, reporting every engine that failed. Reports are
  `report/<scenario>-<browser>.txt` with a `browser:` line. New: `Session.Browser`,
  `Browsers()`, `AllBrowsers`, `InstallCommand`, `Close`. `RequireBrowser` becomes
  `RequireBrowsers` and `UITEST_CHROME`/`BrowserPath` are gone: the browsers are the ones
  Playwright installs (`make test-ui-install`).
- **CI**: the `ui` job is a matrix of the three engines and blocks, like the `sql` job — both
  were optional until milestone M3, which closed in 0.146.0.

### Fixed

- **CI on Go 1.22 was red since 0.148.0**: a blank line in `ui/patterns_test.go` that Go
  1.22's `gofmt` rejects. `make vet`, `make security` and `make fmt` now check `ui/` as CI does.

## 0.150.0 — 2026-09-26

A second date format for the event columns (spec 169, #289).

### Added

- **`ui.APIKeysOpts.LogFormat` and `ui.WebhooksOpts.LogFormat`** (#289) — the same
  `func(*trilha.Ctx, time.Time) h.Node` as `DateFormat`, for the columns that record when
  something happened: a key's last use and a delivery's "when". "When did it fail?" needs the
  hour where "when was it created?" needs a day. Nil falls back to `DateFormat`, so 0.149.0
  screens draw the same. The `blog` example's webhooks screen uses both.

## 0.149.0 — 2026-09-26

Two fixes from the Prosa migration (spec 168, #287, #288).

### Added

- **`ui.APIKeysOpts.DateFormat` and `ui.WebhooksOpts.DateFormat`** (#288) — a
  `func(*trilha.Ctx, time.Time) h.Node` that draws the date cells of `ui.APIKeysTable` and of
  both tables of `ui.WebhooksPanel` instead of `ui.Date`, so a screen that writes dates in the
  product's own format does not show two formats side by side. Nil keeps `ui.Date`; a zero time
  is still "never" or the dash. The `blog` example's webhooks screen uses it.

### Fixed

- **`trilha migrate next` read signals inside comments** (#287) — a JSDoc mentioning
  `SpeechRecognition` in a pure module made every screen importing it, even a single type,
  **C — media capture**. Signals are now looked for with `//` and `/* */` comments blanked out
  (lexically, keeping strings and line numbers), which covers every text signal, not only media.

## 0.148.0 — 2026-09-25

Secrets from files, optional dependencies, mail off the request path and approval by link
(spec 167, #283–#286), and the agent bench's series measurement runs again.

### Added

- **`TRILHA_SECRET_FILE`, `TRILHA_SECRET_PREVIOUS_FILE`, `TRILHA_MAIL_URL_FILE` and
  `TRILHA_MAIL_PASSWORD_FILE`** (#283) — the secrets the framework reads can come from the files
  compose and Swarm `secrets:` deliver, read once at boot and trimmed. Both forms set, or a file
  that cannot be read, is a panic at boot. `trilha audit` reads the secret through its file and
  warns when `TRILHA_MAIL_URL` carries a password outside dev.
- **`trilha.Lookup[T](b) (T, bool)`** (#284) — `Use` for an optional dependency: `false` when
  nothing was provided, so the provision is the one answer to "is it on?". `Use` is built on it.
- **`mail.Options.Tasks` and `Backoff`** (#286) — with a `task` runner, `Send` builds the message,
  queues it as `mail.TaskName` and returns; temporary failures (4xx, timeouts, a server that did
  not answer) are tried again after 5 s, 30 s and 2 min, permanent ones (5xx) are not. The
  pending message lives in memory: a restart before delivery loses it, and the task shows as
  interrupted.
- **Decision links in `approval`** (#285) — `Link(ctx, id, LinkOptions{To, TTL})` issues a
  256-bit token stored as its SHA-256; `ByLink` shows (GET decides nothing), `DecideByLink`
  decides once, recorded as `By: "link:<To>"`. Both mark the response `no-store`,
  `no-referrer`, `noindex`; every failure is the same 404 `ErrLinkInvalid`; the deadline clock
  forgets expired links. `LinkStore` is an optional interface of the `Store` (`Memory()`
  implements it). The page is the app's, `app/aprovar/{token}/page.go`, so the POST gets the
  page route's CSRF check.

### Changed

- **`mail.Options.Timeout` bounds one attempt** and says that a server with send-side antispam
  can take longer than its 10 s default.

### Fixed

- **`bench/agent -measure` stopped at the first baseline run** with
  `lstat …/bench/agent/baseline/comments: no such file or directory`: the read-only workspace left
  out all of `bench/`, including the fixtures the builders read. It now carries
  `bench/agent/apps` and `bench/agent/baseline`, and nothing else of `bench/`.

## 0.147.0 — 2026-09-25

SQL stores for the platform recipes (spec 166): billing and notify keep their rows in the
database once `trilha add store` is in the project, in either order, with no screen changing.

### Added

- **`internal/cobranca/sql.go` and `internal/notificar/sql.go`** — the stores over the tables of
  `migrations/0100_billing.sql` and the new `migrations/0110_notify.sql`, in plain
  `database/sql` with the dialect's placeholders (SQLite or PostgreSQL). A line each recipe and
  the store recipe carry — `trilha:link billing-store`, `trilha:link notify-store` — points
  `cobranca.Banco` / `notificar.Banco` at the pool, whichever is added second.
- **`cobrancatest.Contrato` and `notificartest.Contrato`** — what every store promises, run on
  memory by the package's tests and on whatever the app wired by `TestBillingStoreContract` and
  `TestNotifyStoreContractOnTheApp`.
- **The module `sqltest/`** (its own `go.mod`, modernc SQLite and pgx) and **`make test-sql`**:
  projects generated with the store in both orders, every generated test on a fresh database,
  the rows counted in the tables afterwards; with PostgreSQL's programs installed it starts a
  temporary cluster on 127.0.0.1 and runs there too (`SQLTEST_POSTGRES=1` requires it). An
  optional `sql` CI job.

### Changed

- **The generated `cobranca.Store` is an interface** (memory: `NovoStore`, database: `NovoSQL`)
  and its methods take a `context.Context` and return an `error`; `Esquecer` undoes `Visto`.
  The generated `Notificador` sits on a `notificar.Store`, and `Preferencias`,
  `SalvarPreferencias` and `Fila` take a context and return an error. Projects generated before
  are not touched.
- **The billing webhook answers 500 when the store fails** and forgets the event id, so the
  provider's retry is processed; a refusal by the state machine is still 200. A state change on
  the database is an optimistic update, read again when another replica moved the row.
- **`migrations/0100_billing.sql`** has no foreign key on `plan_id` (the provider's plan may not
  exist locally, and deleting a plan must not take the history) and names the column `period`.
  The migration was never in a published version.
- `CtxPackCost`: billing 356, notify 232.

### Documentation

- The hands-on runner chapter says, in both locales, what makes the Docker sandbox both usable
  and safe: dropping every capability is what forces the agent to run as the worktree's owner
  (without `CAP_DAC_OVERRIDE`, a root agent cannot write a worktree you own), and the project's
  credential enters the container through a file rather than on the `docker exec` command line,
  which `ps` would show to every user on the machine.

## 0.146.0 — 2026-09-25

Finishing M3 (spec 165): the loose ends the UI tests of spec 164 and the close of Tokens 70
pointed at.

### Added

- **`trilha mcp` offers the context tools** — `get_context`, `search_code` and `get_pattern`
  (`mcp.ContextTools`) next to its own, read-only and under the project root, with or without
  `--write`. An agent with no shell gets the same one-read map `trilha ctx` gives.

### Changed

- **`trilha add` prints the price measured in the project.** The cost line at the end is
  `trilha ctx --pack <recipe>` measured after `gen`, in the project that received the recipe;
  `--list` keeps the reference price measured on a minimal project.
- **The login recipe writes `app/error.go` when the project has none**, so the 401 and 403 it
  brings render in the app's layout instead of the framework's bare page (the blog template
  has no error page). A project that has one keeps it.
- **`ui.js` focuses the first invalid field on load**: a form refused with a whole page — a
  422 without `ui.Swap` — gets the same focus a swap gives. The budget of `ui.js` goes from
  29 KB to 30 KB.

### Fixed

- **The logout of the login recipe checked no CSRF token**: `sair` is a `route.go`, an API by
  convention, so another site could sign anybody out. The recipe now writes
  `sair/middleware.go` with `trilha.RequireCSRF`, and the generated test proves the 403.

## 0.145.0 — 2026-09-24

UI tests from end to end (spec 164, the second half of M3 of Tokens 70): the agent proves the
screen works without a person opening a browser. Two layers — the served HTML, checked in
every `go test`, and the running page, driven in Chrome by a module of its own.

### Added

- **`trilha.PageSnapshot`**, from `trilha.CapturePage` or `(*TestResponse).Snapshot()` — the
  response with what changes on every request taken out: the CSP nonce, the CSRF token, the
  request id, cookie values, timestamps and the `Server-Timing` durations become placeholders,
  replaced literally from what the response itself reveals. `MatchGolden(path, update)` holds
  a page to a file; `HasCSRFToken`, `HasCSPNonce`, `HasSafeCookies`, `HasNoSecret`, `HasAria`
  and `FocusedOnError` check what a page promises and return an `error` that says what to
  change. Standard library only; the blog holds its home and login to goldens.
- **The module `github.com/emersonjoe/trilha/uitest`** (its own `go.mod`, chromedp v0.13.6,
  Go 1.23 — the root module gains no dependency). `Run`/`RunWith` build the app once, start
  the binary on a free port and give each scenario a fresh headless Chrome; `Session` has
  `Navigate`, `Click`, `Fill`, `Focus`, `Press`, `Select`, `Upload`, `Text`, `Attr`, `URL`,
  `Eval`, `ClearCookies`, the waits `WaitVisible`, `WantText`, `WantAttr`, `WantFocus`,
  `WantURL`, `WaitJS`, and `CSPViolations`. No screenshots and no sleeps: every step waits for
  its condition up to 30 s; a failure runs once more from scratch and, failing twice, writes
  `report/<scenario>.txt` with the step, selector, expected, got, the fix, the browser console
  and the server log. Without Chrome the scenarios skip; `UITEST_REQUIRED=1` fails them.
- **Sixteen tests** over a project made by `trilha new` and `trilha add login connections
  webhooks billing notify admin`, plus the patterns of spec 163: login, the async form's 422
  focus, fragment swap, upload progress, island hydration, client navigation focus, tooltip
  and pagination by keyboard, the billing screens, notification preferences, the admin door
  walked by an invited reader, CSP and CSRF on every screen, a secret never in the HTML, and
  the report itself.
- **`E_CSP_NONCE`** in the error catalog, and a `trilha audit` rule that points, by file and
  line, at an `h.Script` or `h.Style` written inline without the nonce.
- **`make test-ui`** (the browser scenarios) and **`make test-ui-a`** (the served-HTML checks
  alone, which also run in `make test`); a `ui` CI job, optional until M3 closes.
- The generated tests of `billing`, `notify` and `admin` check every screen with the snapshot:
  token in every form, nonce on every inline script, safe cookies, no provider secret.

### Changed

- **`ui.InvalidIf` and `ui.Errors`** also answer for the indexed names of a field — the
  `files[1]` that `c.Files` gives a refused file marks and explains the one input called
  `files`, with the message of the lowest index.

### Fixed

- **A swap kept no focus** when the control inside it had no id or name: Enter on the pager's
  Next left the focus on `<body>`. The same control is found again by `rel`, or the region
  itself takes the focus.
- **An accepted upload erased its form**: the 204 with `Trilha-Location` was swapped in as an
  empty body. `ui.upload.js` now follows the address, as `ui.js` does for any form.
- **The upload pattern, the billing plan form and the notification preferences** did not mark
  the field that failed, so a 422 had nothing to focus.

## 0.144.0 — 2026-09-24

UI patterns for agents (spec 163, the first half of M3 of Tokens 70): the screens the site
already demonstrates become data an agent asks for, with a snippet that compiles.

### Added

- **`ui.Pattern` and `ui.Patterns()`** — six screen patterns (`list-with-filter`,
  `async-form`, `approval-inbox`, `dashboard-chart`, `master-detail`, `upload-progress`),
  each with a summary, the components it takes, a complete `page.go` of at most 60 lines, the
  data contract and the accessibility notes. The snippets are files in `examples/patterns/`,
  compiled with the repository; `ui/patterns_snippets.go` is generated from them
  (`make golden`), and tests hold every named component to the catalog and to the snippet,
  the budget to 60 lines and every POST form to its CSRF token.
- **`trilha ui patterns [name] [--json]`** — one line each, one pattern in full, or the
  stable JSON an agent reads (held to a golden).
- **`get_pattern`** in `mcp.ContextTools` and on the docs MCP server: one pattern whole.
- **"Use this pattern"** under each pattern's demo on the site, in both languages; the
  reference and the kit catalogue list `Patterns`.
- **The uidoc catalog points at the patterns** each component takes part in, and
  `trilha ui describe` says them; every pattern renders to a golden with fixed data.

### Fixed

- Two doc examples in `ui` wrote `h.EncType`; the function is `h.Enctype`.

## 0.143.0 — 2026-09-24

Platform recipes (spec 162, milestone M2 of Tokens 70): the agent composes verified features
instead of writing them. Three recipes that write application code — no line of runtime, kit
or `auth` changes, and the public API surface is the same.

### Added

- **`trilha add billing`** — charging without a coupled provider. Plans, subscriptions on a
  closed state machine (`trial → active → past_due → canceled`), invoices, and the four tables
  as `migrations/0100_billing.sql` in the store recipe's convention. The provider calls
  `POST /webhooks/billing`, signed over `timestamp.body` (`webhook.Verify`, five-minute
  window), the secret read from the sealed `billing-webhook` connection; every refusal is one
  `401` with `E_BILLING_WEBHOOK_UNSIGNED`, and an event id is applied once. A failed charge
  sends a reminder by e-mail as a task; the third cancels. The screens sit behind an
  `auth.Policy` of two roles, `billing:reader` and `billing:admin`, the CSV export for the
  second only, and every write that touches money is audited.
- **`trilha add notify`** — one call, `Notificar`, that follows each person's channel, quiet
  hours (the digest respects them too) and daily digest, with a per-channel, per-person hourly
  limit that leaves `E_NOTIFY_RATE` in the outbox. The outbox screen, for administrators,
  resends and sends today's digest. E-mail is wired; the webhook and WhatsApp channels are
  wired by lines the `webhooks` and `channel-whatsapp` recipes also carry, in either order.
- **`trilha add admin`** — the backoffice made of recipes: `users`, `audit`, `approvals` and
  `search` under `app/admin/`, plus the deny-by-default `middleware.go` (only the `admin`
  role, the screen written there tomorrow included) and the landing screen.
- **Every recipe has a price.** `Recipe.CtxPackCost` is what `trilha ctx --pack <recipe>`
  costs in estimated tokens on a minimal project, measured by `TestRecipeCtxPackCost`.
  `trilha add --list` shows it on every line, `--list --json` carries it as
  `ctx_pack_tokens`, and `trilha add` ends with it.
- **A recipe can be made of recipes**: `Recipe.Includes` applies other recipes first, in the
  folder `Recipe.At` names, their needs checked before anything is written.
- **`trilha audit`** warns when billing's secret lives in connections kept in memory — a
  restart would forget it and every event would be refused.
- **The catalog** explains `E_BILLING_WEBHOOK_UNSIGNED` and `E_NOTIFY_RATE`; three cookbook
  pages (`/cookbook/billing`, `/cookbook/notifications`, `/cookbook/backoffice`, and the
  Portuguese mirrors) with the command, what arrives, the price and how to extend.
- **Goldens of what each platform recipe writes** under `internal/recipes/testdata/`
  (`make golden` rewrites them), and an e2e that applies them next to the recipes they tie to,
  with `trilha check` green and every test the plan names passing.

### Changed

- **The users screen audits its decisions**: a role changed, an account deactivated, a reset,
  an invitation — each with the actor and the person.
- **`trilha ctx` recognises a recipe that writes no marker** (users, mail, admin) by its
  files, so `ctx --pack users` answers.

### Fixed

- **The approvals and search recipes' own tests** assumed their screens sat at the root and
  failed under `app/admin/` — where the app template puts them. They sign in through
  `sessaotest`, which knows where the login is.

## 0.142.0 — 2026-09-24

The gate that teaches (spec 161, the second half of M1): every failure of `trilha check`
names its stable code, and the code's page holds the cause, the fix and an example. No
runtime or kit change; `internal/checkerr` is internal and the CLI's JSON output was never a
guaranteed surface.

### Added

- **`internal/checkerr`**, the single catalog of stable codes: the gates
  (`E_GOFMT`, `E_VET`, `E_VET_PRINTF`, `E_TEST`, `E_AUDIT`, `E_OPENAPI`, `E_I18N`,
  `E_GEN_STALE`, `E_API_SURFACE`, `E_CTX_BUDGET`), the scanner's conventions
  (`E_DUPLICATE_ROUTE` and friends) and the runtime hints (`E_REDIRECT_ABSOLUTE` and
  friends), each with its cause, its fix and an example. `TestErrorCatalogComplete` sweeps
  the source for `E_*` literals and refuses a code nobody explained.
- **The gate carries the teaching.** Every problem `trilha check` prints now has its code;
  the JSON form is the plan's contract — one `status`, and `failures[]` with
  `tool/code/file/line/message/hint/doc`. Exit codes split by audience: 0 green, 1 a failed
  gate, 2 misuse.
- **Two gates join the order.** govulncheck, opt-in through `TRILHA_CHECK_VULN=1`, emits
  `E_VULN_<advisory id>` — the family entry says the upgrade; the API-surface lock speaks
  where a surface exists, `E_API_SURFACE` with the diff.
- **The catalog is the page.** `/docs/errors` and `/pt/docs/errors` are generated from the
  table, with a server-side search and an anchor per code; `/docs/errors/<code>` serves any
  entry, not only the runtime's four.
- **`get_error` on the docs MCP server**: the catalog entry for a code the agent just saw,
  family codes answering their family.
- **The reference pages** document the tools in both languages.

### Changed

- **`check --json` changed shape** (spec 161's contract replaces the spec 047 one). The
  human output is the same, and the steps' order is unchanged: cheapest first, stopping at
  the first failure.

## 0.141.0 — 2026-09-24

Context under budget (spec 160, the second milestone of Tokens 70): the agent stops opening
files to find out what the project has. No runtime or kit change; the CLI gains flags and the
map gains sections. Nothing here is part of the public API surface.

### Added

- **`internal/tokbudget`**: the one estimator every tool shares — four characters per token,
  rounded up, and every number it produces is labeled `est.`.
- **`trilha ctx --pack app|<recipe> --budget N --strict`**: the map sliced for one job. The
  cut order is contracts, recipes, conventions — routes are never cut — what did not fit is
  named, and `--strict` turns the cut into `E_CTX_BUDGET`.
- **The map prices itself**: `trilha ctx` ends with its estimated token cost, lists the
  recipes the project installed (read from the markers the recipes write into `setup.go`) and
  the conventions the tree actually uses.
- **`mcp.ContextTools`**: `get_context` and `search_code` for a project's own MCP server —
  the budgeted map, and `path:line` windows instead of whole files.
- **A priced llms.txt per recipe** (`/llms/recipes/<slug>.txt`, and the Portuguese mirror):
  the pages the recipe touches, each with its estimated cost and the total, then the recipe's
  page verbatim. The recipe's HTML page wears the same number as a badge.
- **The docs MCP server gains the two tools** over its own material: `get_context` prices the
  pages a recipe touches, `search_code` opens windows into the cookbook's Go sources,
  embedded and commit-tested against `examples/cookbook`.
- **The Learn chapter** "Context under budget", both locales, with the cut order and its
  floor.

### Changed

- **`AGENTS.md` v2**: four fixed sections — the map first, the recipes installed, the gates,
  the narrow-reading rules — tested to stay under 2,500 estimated tokens. It points at
  `trilha ctx` instead of copying the map, and the command invariant is now one-way: every
  command the file names must exist, never a typo of one.
- **`trilha ctx` quotes less**: string literals inside a `Provide` expression are masked, so
  a secret written next to the code it guards cannot leak into the map an agent reads.
  `TestCtxNeverLeaksSecrets` holds every output form to it.

## 0.140.0 — 2026-09-24

The ruler measures before it cuts (spec 159, the first milestone of Tokens 70): the agent
ruler now measures every scenario **against a committed Go-pure twin**, and the site publishes
the series. No runtime, CLI or kit change; nothing here is part of the public API surface.

### Added

- **The savings series.** Every scenario of the ruler that has an honest standard-library twin
  is measured on both sides — as Trilha asks it, and as the same task in pure Go
  (`net/http` + `html/template`), with the baseline committed under `bench/agent/baseline/`,
  one `go.mod` each, stdlib alone. The saving is derived wherever it is read
  (`1 − tokens(Trilha)/tokens(pure Go)`); the series file records what was spent, nothing
  else. The first real measurement is the maintainer's to run (`make bench-agent-measure`).
- **Four scenarios** (`s5-login`, `s6-crud`, `s7-tela`, `s8-conserto`) with committed starting
  apps under `bench/agent/apps/`. The s8 app carries three planted defects — a duplicate
  route, a form that posts without the CSRF token, a validation rule misspelled — and its own
  tests prove both directions: red as committed, green under the three canonical fixes.
- **Frozen prompts.** Every prompt of the ruler now lives in `bench/agent/prompts/` with its
  SHA-256 pinned in `CHECKSUMS.txt`; the eight v1 prompts moved byte-for-byte, so the
  historical series stands. `TestScenarioPromptsFrozen` refuses a ruler whose contract moved.
- **The regression gate.** `make bench-agent-verify MIN=n` fails when the average saving
  misses the milestone target, when any scenario is under 60%, when any scenario regressed
  more than five points against its own previous measurement, or when the series is
  incomplete.
- **/custos and /pt/custos**: the series as a page — the average saving as the hero number,
  the milestone bar (45/60/70), a per-scenario table that becomes cards on the phone, a
  server-drawn bar chart, and the methodology in prose. The embedded copy of the series is
  commit-tested against the ruler's file, and every number on the page is checked against an
  independent reading of it. An empty series says the first measurement is pending instead of
  inventing one.
- **The ruler chapter** in the Learn section, both locales, with the challenge every chapter
  carries.

### Changed

- **The bench workflow** (`.github/workflows/bench.yml`): dispatch and a weekly schedule,
  never a PR. It proves the ruler dry first, measures only when the repository carries the
  agent's credentials, gates the series, and hands the result to the maintainer as a pull
  request — no third-party action enters the chain.

## 0.139.0 — 2026-09-19

Documentation only. Companion to
[trilha-runner#8](https://github.com/emersonjoe/trilha-runner/pull/8).

### Documentation

- **The hands-on runner chapter follows trilha-runner 0.3.0 in both locales**, rewritten as a
  walk rather than a list: a check that measures (`eval` metrics with a threshold that fails
  the task even when the script exits 0, the dataset manifest hashed and never the data),
  `--sandbox docker` with the services the agent manifest declares (answering by name on their
  own network; the worktree as the only writable path, one CPU, 1 GiB, 256 PIDs,
  `no-new-privileges`, no Docker socket), `depends_on` with an alias in front and
  `next --repo alias=path`, worker `--label` and `--capacity`, per-project model access with the
  residency refusal as `stage: policy` evidence, delivery profiles with `steps[]`, the `migrate`
  gate before `switch`, `health[]` per service and the rollback that reverses the schema only
  when the migration said it could, and the `claude-code` driver. The four short sections
  0.138.0 added on the same subjects are folded into these.

## 0.138.0 — 2026-09-19

Documentation only: the agentic chapters of the site catch up with what Trilha Spec 0.3,
Trilha Runner and Trilha Cloud already do. No runtime, CLI or kit change.

### Documentation

- **The agentic-protocol chapter reads the whole of a spec's front matter.** The status
  lifecycle (`draft`, `approved`, `done`, `rejected`, `superseded`, with `--supersedes` and
  `--depends`), the security impact the tools carry (`--asset`, `--boundary`, `--control`,
  `--evidence`), project limits with `project pause` and `resume`, the `run` evidence record
  with its cost fields, and Ed25519 signing of what a runner attests (`keygen`, `--sign-key`,
  `--verify`). It sits beside the protocol 0.3 section — metric gates, milestones,
  attestations with quorum, cross-repository dependencies — and the MCP tool list names
  `trilha_coverage` and `trilha_attest`.
- **The agentic-runner chapter documents the same from the runner's side**: project-scoped
  AI and residency, metric gates, cross-repository dependencies, Compose delivery and the
  Docker sandbox.
- **The agentic-cloud chapter gains chapters 13 to 18**: pause, resume and circuit breaker;
  evals, signed attestations, quorum, export and metrics; the GitHub App, signed webhooks and
  the way back; Postgres, migration, backup and retention; provider, policy, scheduling and
  cost per project; multi-service promotion with approval and report; organizations, roles,
  OpenID Connect and the program board.
- **`TestPortuguesTraduzEmVezDeCairNoIngles` closes the door the #274 fallback opened**: a
  key dropped from the Portuguese table would be served in English with the `<no value>` test
  still green. The test now asserts every key is translated, not borrowed, and that the
  `Sprintf` verb survives the translation (from PR #276 by team-humaki).

English and Portuguese in the same commits.

## 0.137.0 — 2026-09-18

Spec 158. Closes [#266](https://github.com/emersonjoe/trilha/issues/266),
[#267](https://github.com/emersonjoe/trilha/issues/267),
[#268](https://github.com/emersonjoe/trilha/issues/268),
[#269](https://github.com/emersonjoe/trilha/issues/269),
[#270](https://github.com/emersonjoe/trilha/issues/270),
[#271](https://github.com/emersonjoe/trilha/issues/271),
[#272](https://github.com/emersonjoe/trilha/issues/272),
[#274](https://github.com/emersonjoe/trilha/issues/274).

Seven issues from one place: a public-sector programme whose four products each needed
something every public application writes by hand and nobody gets right the first time.

### Added

- **`webhook.VerifyHMAC(r, webhook.HMACOpts{…})` receives somebody else's webhook** (#266):
  Meta, GitHub and Stripe sign a delivery with an HMAC of the raw body, and the hand-written
  answer reads the body twice, compares in variable time and has no size limit. This reads it
  once under `MaxBody`, hex-decodes, compares with `hmac.Equal`, and returns the same
  `ErrSignature` for every way it can fail. `HMACNoPrefix` says "no prefix", because an empty
  `Prefix` already means the default. The recipe `trilha add channel-whatsapp` writes the
  verification handshake, the normalisation of the Cloud API payload into a `Message`, dedup by
  message id, and the sending client, with the 24-hour window in the delivered code instead of
  discovered in production. `TestReceitaWhatsApp` and the fixtures in the generated project —
  text, audio, image, document, location, reaction, edited message and delivery status — are
  the proof.
- **`trilha.CheckDigit` and `trilha.HasCheckDigit`** (#267) are the two ISO 7064 MOD 97-10
  digits that reject a mistyped protocol number before the database sees it. The recipe
  `trilha add public-lookup` writes the screen a citizen uses with no account: a code plus a
  second factor, a limiter per IP **and** per code, a constant-time comparison of the factor,
  and one identical answer for "no such code" and "wrong factor" — because two different
  answers are an enumeration oracle. Only events the server marked visible are rendered, and
  the query is audited with the code masked.
- **Offline forms that survive the network dropping** (#268): a route folder declares
  `var Offline = true`, the same way it declares `var Kind`, and `App.OfflineRoutes()` hands
  that list to the service worker. `trilha.OfflineForm(c)` marks a form and mints an
  `Idempotency-Key`; `ui.OfflineScript(c)` queues the submission in IndexedDB when the network
  is gone and replays it in order when it returns; `ui.Outbox(c)` shows how many are waiting
  and the last error. On the server `trilha.Idempotent(c, ttl)` tells the handler a replay is a
  replay, `trilha.QueuedAt(c)` gives the client's stamp for last-write-wins, and
  `Config.Idempotency` swaps the in-process store. `trilha add pwa-offline` writes the service
  worker, which caches the shell and the declared routes and never stores a response carrying
  `Set-Cookie` or `no-store`.
- **Voice** (#269): `ui.Recorder(c, ui.RecorderOpts{…})` records with `MediaRecorder` and sends
  through the same progress upload the dropzone uses, falling back to a file input with
  `capture` when the browser refuses the microphone — no inline script, the CSP untouched.
  `ai.Client.Transcribe` and `ai.Client.Speak` speak the OpenAI audio protocol, so the same
  client that talks to OpenAI talks to a local Whisper. The size limit is checked before the
  request leaves.
- **One language per request, and the app's own messages** (#270): `Config.Locales` turns
  `c.Locale()` from one value per process into a negotiation — the preference stored in the
  session, then `?lang` (remembered in a cookie), then `Accept-Language`, then the default.
  `trilha.LoadCatalog` reads `i18n/<locale>.json` embedded with `embed`, and `c.T(key, args…)`
  looks a message up with simple plurals and a fallback chain, so Haitian Creole can fall
  through French to Portuguese. A key that is missing falls back and is never rendered raw.
  `trilha i18n extract` and `trilha i18n missing` find the gaps, and `trilha check` fails on a
  key missing from the default locale.
- **Units inside the organisation** (#271): `auth.Tenant` answers which organisation, and now
  `auth.Unit`/`auth.Units` answer which department. The scope rides in the grant value
  (`auth.Grant("edit", auth.ScopeUnitTree)` is `"edit/tree"`), so every policy already written
  keeps its meaning and the permission grid keeps working. `Policy.CanIn` and
  `sso.Policy(p, module, level).In(c, unit)` are the check for the route that receives the
  resource's unit: a sibling department is 403, a manager with tree scope sees everything below
  them, and the unit lands in `Actor.Unit` so the audit trail can answer "which department".
  `trilha audit` now warns about a route guarding a unit-scoped module that never calls `.In`.
- **`Config.OnRequest`** (#272) is a generic, dependency-free seam: one hook per request that
  sees the route template and the final status and may replace the context. The optional module
  `otel/` uses it — its own `go.mod`, like `bench/` — to export OTLP spans carrying
  `http.route`, the status and the tenant id, never the concrete path and never PII. The core
  keeps its zero dependencies, and `TestNoExternalDeps` is untouched.

### Fixed

- **`trilha add share-link|blob|approvals --lang pt` wrote `<no value>` on the screen**
  (#274): seventeen keys lived only in the English table, and `words` returned the Portuguese
  one whole, with no fallback. A missing key is not an empty string — `text/template` writes
  `<no value>` — so three recipes shipped a page whose heading was literally that. The keys are
  translated, and a key the Portuguese table does not carry now falls back to English, because
  a translation somebody still owes is a smaller problem than a heading nobody can read.
  `TestNenhumaReceitaEscreveValorAusente` adds every recipe in both languages and reads what
  was written, so the next forgotten key fails a test instead of a screen.

## 0.136.0 — 2026-09-17

Spec 157. Closes [#251](https://github.com/emersonjoe/trilha/issues/251),
[#252](https://github.com/emersonjoe/trilha/issues/252),
[#253](https://github.com/emersonjoe/trilha/issues/253),
[#254](https://github.com/emersonjoe/trilha/issues/254),
[#255](https://github.com/emersonjoe/trilha/issues/255),
[#256](https://github.com/emersonjoe/trilha/issues/256),
[#257](https://github.com/emersonjoe/trilha/issues/257),
[#258](https://github.com/emersonjoe/trilha/issues/258),
[#259](https://github.com/emersonjoe/trilha/issues/259),
[#260](https://github.com/emersonjoe/trilha/issues/260),
[#261](https://github.com/emersonjoe/trilha/issues/261),
[#262](https://github.com/emersonjoe/trilha/issues/262),
[#263](https://github.com/emersonjoe/trilha/issues/263),
[#264](https://github.com/emersonjoe/trilha/issues/264),
[#265](https://github.com/emersonjoe/trilha/issues/265).

### Added

- **`ui.Cols(n...)` says how many columns a `Grid` has** (#263): `ui.Grid(ui.Cols(2, 4), ...)`
  is two columns below 1024px and four from there up, 1 to 6, as classes and not a style
  attribute. Without it the grid keeps fitting as many 16rem columns as the width takes.
- **`ui.Subtitle("…")` under the title of `ui.PageHeader`** (#262): read like `ui.Back`, drawn as
  the muted line below the title; everything else is still an action.
- **`SearchBoxOpts.Submit`** (#264) adds a submit button with that label to the search box, so a
  GET form without a script has something to tap besides Enter.
- **`Security.CSPRemove`** (#252) takes tokens out of directives of the default policy —
  `{"style-src": {"'unsafe-inline'"}}` — keeping the nonce, `frame-ancestors` and the relaxation
  `Ctx.Inline` applies, instead of rewriting the whole policy with `CSP`. A directive left empty
  becomes `'none'`.
- **`Ctx.Pipe` carries `X-Robots-Tag`**, and `Config.PipeHeaders` names more headers to carry
  (#251). `Set-Cookie`, `Content-Security-Policy` and `Strict-Transport-Security` never travel,
  listed or not.
- **`trilha add` takes several recipes in one call** (#253), applied in the order given, each
  with its own block of output; every name is resolved before the first file is written, so
  `trilha add login typo` writes nothing and names the typo.
- **`ui.Badge(ui.Sm())`** now has a rule: the `ui-badge-sm` the kit already wrote is drawn.
- **The reference lists the kit's hooks** (#265): the classes the kit writes on purpose with no
  rule, so the app's stylesheet has something to hang on. `TestEveryClassTheKitWritesIsDrawnOrAHook`
  keeps that list the only exception.

### Fixed

- **`trilha add … --lang pt` after the recipe name was never read** (#254): the flag package
  stops at the first positional, so `login users audit --lang pt` applied one recipe in English
  with exit 0. Flags now count wherever they stand.
- **`ui.Shell` collapsed left the page at width zero** (#255): the collapsed grid is one column,
  and the page takes the whole width.
- **The phone drawer of `ui.Shell` is no longer the desktop preference** (#256): below 768px the
  sidebar is a drawer, closed by default, opened by the toggle over a veil, with a close button
  of its own; the veil, a link of the menu or `Escape` closes it, and nothing is remembered. The
  desktop `ui-sidebar-collapsed` still persists in `localStorage`.
- **`ui.Alert` without an icon put the title beside the description** (#257): without an icon
  the alert is one column.
- **`relativeText` pluralises in pt-BR** (#258): "há 8 meses", "em 2 anos".
- **`ui.CardHeader` makes room for an action** (#260): a `Button` or `Badge` placed in it sits at
  the right of the title instead of stretching across.
- **`ui-tabs-list` scrolls sideways** (#261) instead of clipping the last tabs on a phone; a tab
  keeps its label on one line.
- **`ui.ConnectionsPanel` wrote `ui-inline` for a class that is `ui-inline-form`** — the same slip
  #265 reported in an app, found in the kit by the new test.
- **#259 (`ui.Bars` clipping the longest value) was already fixed by spec 150**, #195: the viewBox
  grows to fit the label (`TestBarsReservaEspacoParaORotuloMaisLongo`). Closed with no change.

## 0.135.0 — 2026-09-17

Spec 156. Closes [#250](https://github.com/emersonjoe/trilha/issues/250).

### Added

- **`approval` supports committee decisions.** `Request.Quorum` keeps a request `Pending` until
  that many distinct people have decided it; `Record.Votes` holds one `Vote` per decident, and a
  second `Decide` from the same person returns `ErrAlreadyVoted` instead of counting twice.
  `Quorum` zero or one keeps today's behaviour: closing on the first vote.
- **`ui.Inbox` rows can carry their own action.** `InboxRow.Action` replaces the default
  approve/reject form when a row's action is a form step or something else the application
  draws; `InboxRow.Progress` shows quorum progress ("1/3") beside the row's state.

### Fixed

- **`ui.SchemaForm` draws the label of a `display` field.** A field with `Type: "display"` and a
  `Label` now renders both; without a label, the value alone renders as before.
- **`ui/inbox.go`'s decide buttons use `ui.Submit`** instead of `ui.Button` plus an explicit
  `h.Type("submit")`.

## 0.134.0 — 2026-09-15

Spec 155. Closes [#50](https://github.com/emersonjoe/trilha/issues/50),
[#115](https://github.com/emersonjoe/trilha/issues/115),
[#117](https://github.com/emersonjoe/trilha/issues/117),
[#118](https://github.com/emersonjoe/trilha/issues/118),
[#119](https://github.com/emersonjoe/trilha/issues/119),
[#179](https://github.com/emersonjoe/trilha/issues/179),
[#183](https://github.com/emersonjoe/trilha/issues/183),
[#184](https://github.com/emersonjoe/trilha/issues/184),
[#185](https://github.com/emersonjoe/trilha/issues/185),
[#200](https://github.com/emersonjoe/trilha/issues/200),
[#212](https://github.com/emersonjoe/trilha/issues/212),
[#213](https://github.com/emersonjoe/trilha/issues/213),
[#216](https://github.com/emersonjoe/trilha/issues/216),
[#229](https://github.com/emersonjoe/trilha/issues/229),
[#230](https://github.com/emersonjoe/trilha/issues/230),
[#231](https://github.com/emersonjoe/trilha/issues/231),
[#233](https://github.com/emersonjoe/trilha/issues/233),
[#234](https://github.com/emersonjoe/trilha/issues/234),
[#235](https://github.com/emersonjoe/trilha/issues/235),
[#237](https://github.com/emersonjoe/trilha/issues/237), and
[#240](https://github.com/emersonjoe/trilha/issues/240).

### Added

- **One-command CRUDs now cover tenancy, policy and compact schema forms.** `trilha generate crud`
  accepts `--tenant`, `--policy <module>` and `--schema`, composes their middleware, scopes memory
  and SQL stores by tenant, and keeps the generated project readable and testable.
- **The documentation site is an MCP server.** `POST /mcp` exposes read-only `search_docs`,
  `get_page` and `get_recipe` tools from the same bilingual documentation corpus.
- **Runtime errors have a generated catalog.** `trilha.ErrorGuides` feeds both `Hint` defaults and
  exportable `/docs/errors/<code>` pages; the agent benchmark now includes “fix this error” and
  “add a CRUD” scenarios.
- **New UI capabilities.** `ui.Audio`, `ui.InstallApp`, addressable tabs, chat sources, tree loading
  messages and unpickable branches, and row actions for deadline lists cover the remaining gaps.
- **A complete PWA recipe.** It includes the manifest, service worker/install runtime, 192px and
  512px icons, standalone detection and an end-to-end cookbook example.

### Changed

- **Island posts preserve binary bodies.** `Blob`, `File`, `FormData` and `ArrayBuffer` travel as
  their native request bodies while the island CSRF contract remains intact.
- **Multipart memory is independently bounded.** `Config.MaxFormMemory` defaults to 32 MiB while
  `MaxBodyBytes` remains the total request limit.
- **OpenAPI optional defaults remain representable.** Generated client fields use pointers when a
  non-zero default must coexist with an explicit zero value.
- **Connections can report write-only secret presence.** `Connection.HasSecret` and
  `ui.SecretFieldWithPresence` preserve credentials stored outside the process.

### Fixed

- `trilha client` lowercases the first Unicode rune without corrupting UTF-8.
- `trilha new --template app --with ""` still includes dependencies required by the template.
- `trilha migrate next` recognizes named modal components, confirm calls and ARIA modal signals.
- The generated API-key revoke form sends the action expected by its handler.
- Decimal formatting rounds midpoint values away from zero, matching JavaScript and ICU.
- Tree and tree-picker async states now contain useful pending/failure text.

### Documentation

- English and Portuguese references cover every new API and flag, the PWA recipe, chat sources,
  binary island requests, secret presence and the hosted documentation MCP endpoint.
- The roadmap closes the remaining Phase 9 work and records this release as one aggregate batch.

## 0.133.0 — 2026-09-15

Spec 154. Closes [#248](https://github.com/emersonjoe/trilha/issues/248) and
[#249](https://github.com/emersonjoe/trilha/issues/249).

### Added

- **A stable UI catalogue for tools and agents.** `trilha ui components --json`,
  `trilha ui icons --json` and `trilha inspect api ui.Component` expose the framework's
  component contracts and supported icon names without requiring source-code inspection.
- **Accessible feedback for asynchronous forms.** `ui.FormError()` and the browser runtime
  helpers `ui.formError`, `ui.clearFormErrors` and `ui.formPending` keep failures inside the
  active form or dialog, focus the relevant error, mark fields invalid and reliably restore
  pending controls. Remote messages are inserted as text rather than HTML.

### Changed

- **Operational UI tokens are part of the theme contract.** Light and dark themes now expose
  semantic success, warning, information and destructive colors plus reusable shadow levels.
- **The bilingual site teaches the complete async form flow.** The UI chapters include a live
  dialog demonstration and copyable English and Portuguese examples covering capture before
  `await`, pending state, field feedback and cleanup.

## 0.132.0 — 2026-09-13

Spec 153. Closes [#246](https://github.com/emersonjoe/trilha/issues/246).

### Documentation

- **The Trilha Cloud tutorial now starts with the zero-CLI Product Studio path.** Operators
  configure the managed workspace once; product creators then generate the user-registration
  application, run its first Trilha Spec task through Trilha Runner, inspect evidence and approve
  it entirely in the Cloud UI. English and Portuguese include real screenshots from the approved
  end-to-end run and document the NIST/OWASP trust boundaries.

## 0.131.0 — 2026-09-13

Spec 152. Closes [#245](https://github.com/emersonjoe/trilha/issues/245).

### Security

- **NIST SSDF 1.1 and OWASP ASVS 5.0 are now release gates, not labels.** Specs and pull
  requests record trust boundaries, applicable controls, exceptions and evidence;
  `make security` runs vet, the race detector and a pinned `govulncheck` under Go 1.25.13.
- **Trusted CI has a least-privilege self-hosted path.** Reviewed `main` pushes and manual runs
  may use the repository-specific `eoslab` account, while pull requests and the privileged Pages
  deployment stay GitHub-hosted. Actions are pinned by commit, credentials are not persisted and
  self-hosted caches are removed after each job.

### Documentation

- **A bilingual secure-development baseline maps required evidence to NIST SSDF, OWASP ASVS
  5.0 Level 2 and OWASP Top 10:2025.** The policy explicitly describes alignment rather than
  certification and includes runner compromise response.

## 0.130.0 — 2026-09-13

Spec 151. Closes [#244](https://github.com/emersonjoe/trilha/issues/244).

### Documentation

- **End-to-end Trilha Cloud tutorial.** The control-plane Learn chapter now walks through
  starting and configuring the Cloud, generating a real user-registration application,
  wrapping `trilha check` in a configurable `make check` target, creating a spec and task,
  registering the project, issuing a scoped key, queueing work, running `trilha-runner`,
  inspecting evidence and approving the run. The same walkthrough then exercises the generated
  application's administrator login, invitation, first password, invited-user login, password
  change and second login. English and Portuguese carry the same commands and ten screenshots
  captured from the homologated UI.

### Added

- **Block images in the documentation Markdown.** `![alt](src "caption")` renders a responsive
  `figure` with lazy loading, escaped attributes and an optional caption. Site-rooted image URLs
  receive `TRILHA_BASE_PATH`, with regression coverage for the `/trilha` GitHub Pages export.

## 0.129.0 — 2026-09-13

Spec 150. Closes [#195](https://github.com/emersonjoe/trilha/issues/195),
[#198](https://github.com/emersonjoe/trilha/issues/198),
[#202](https://github.com/emersonjoe/trilha/issues/202).

### Fixed

- **`ui.Bars` no longer cuts the value label of its tallest bar.** The value was written
  starting at `barX + width-of-the-widest-bar + 6`, inside a `viewBox` that stayed 320 units
  wide no matter what; the tallest bar always has the widest possible bar, so its label was
  always the one closest to the edge, and past a `viewBox` a browser cuts. The drawing now
  widens the `viewBox` to `max(320, barX + barMax + 6 + 7 × runes of the longest Datum.text())`
  — the same width-per-character estimate the framework has always used for anything it cannot
  measure server-side. A series whose longest label already fit in 320 units draws exactly as
  before.
- **`ui.Button` no longer writes `type` twice.** The default `type="button"` used to be
  appended after whatever the caller passed, so `ui.Button(h.Type("submit"), …)` rendered
  `type="submit" type="button"` — invalid HTML that only submitted because the caller's
  attribute happened to come first in the markup. `Button` now skips its default when a caller
  already set a `type`.
- **`ui.WebhooksPanel` draws a "Reactivate" button on a revoked subscription.** A `Revoked` row
  used to have no button at all: the only way back was registering the endpoint again, which
  rotates the secret and forces whoever integrates to reconfigure their end. The new button
  posts `action=activate` with the row's `id`, the same hidden-form mechanism `Revoke`, `Retry`
  and `Ping` already use. `webhook.Hooks.Handle` does not answer `activate` yet — the button is
  for applications whose own handler already knows how to turn a subscription back on.

## 0.128.0 — 2026-09-13

Spec 149. Closes [#201](https://github.com/emersonjoe/trilha/issues/201),
[#210](https://github.com/emersonjoe/trilha/issues/210).

### Added

- **`c.Send(name, body, ctype, trilha.SendOpts{…})`: `Inline` and `Attachment` with the two
  answers three arguments cannot give.** `SendOpts.Inline` picks between the two, and everything
  else about the response is the same envelope — sanitised name, `nosniff`, framing relaxed on
  this response only.
- **`SendOpts.Size` answers `Range` over a body that cannot seek.** Until now only an
  `io.ReadSeeker` got `http.ServeContent`; the body of another service's answer — which is
  exactly what an app in front of `Config.Upstreams` serves — was copied whole with 200. Without
  a 206, `<audio>` and `<video>` in Safari on iOS do not seek: "jump to minute 3" downloads the
  whole file. Give `Send` the length the other service declared and the first answer promises
  `Accept-Ranges: bytes` with `Content-Length`, a `Range` comes back as 206 with `Content-Range`
  and only those bytes, a range outside the file is a 416 with `bytes */size`, and more than one
  range is answered whole. The prefix is discarded as it arrives — reading the file into memory
  to get a seekable body would cost the whole audio on every request for 64 KB of the middle.
- **`SendOpts.ContentRange` takes the body that already is the slice.** When the other service
  answers `Range` itself, forward the header and hand back its 206: the value is checked, the
  status becomes 206, `Content-Length` is computed from the range and nothing travels twice.
  `Size` and `ContentRange` together are an error — two different claims about the same body.
- **`SendOpts.NeutralizeScript` serves an SVG (or HTML) inline with the script turned off.**
  Refusing `image/svg+xml` inline is right, but a white-label product accepts a logo in SVG and
  that logo has to reach the sign-in screen; the way out used to be writing the response by hand
  and losing the envelope with it. The option is the explicit "I know what an SVG is", and the
  policy is the kit's, not each app's:
  `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'self'`,
  written over an app's own `Security.CSP` because here it is the condition for the document to
  go out. It opens the script door and no other: an `application/zip` inline stays refused.

### Fixed

- **`c.Inline` refusing a media type is now a value a screen can handle.** The refusal comes
  back wrapped in **`trilha.ErrCannotInline`**, so `errors.Is` tells "this content does not show"
  from "this code is wrong" and the screen draws its own fallback instead of falling into the
  error page. The message still names the type and the two ways out.

## 0.127.0 — 2026-09-13

Spec 148. Closes [#203](https://github.com/emersonjoe/trilha/issues/203),
[#204](https://github.com/emersonjoe/trilha/issues/204).

### Fixed

- **A file in `Public` or `Mounts` is served even when a route with a wildcard matches its
  address.** `serveStatic` used to run only from the fallback, which is the mux's `"/"` route —
  after every typed route. An app with `/{lang}` at the root (the `/en`, `/es`, `/fr` of the
  product) therefore handed `/ui.css` to the page, and the file was never served: the stylesheet
  came back as whatever that route answers, which with a session middleware in front of it is a
  401 or a 303. The symptom is silent and expensive — the pages asked for in the tests come back
  right, and the only thing that breaks is the one nobody asserts. Now a `GET`/`HEAD` is answered
  by the route spelled out in full, then by the file, then by the route with a wildcard. A route
  written by hand still owns its address, and `c.Asset()` warns (once per path) when the URL it
  hands out belongs to one of those, which is the only case left where the address does not reach
  the file.
- **Two patterns that resolve by segment specificity no longer panic in `Register`.**
  `/o/{slug}/login` and `/{lang}/cards/{deckId}` both match `/o/cards/login`, and
  `http.ServeMux` refuses to register a pair where neither is more specific by its rule —
  which an app ported from a file-based router hits on the first run, with both URL trees
  already published. Trilha now reads patterns **segment by segment, left to right**: a literal
  beats a `{param}`, which beats a `{path...}`, and a tie on every comparable position goes to
  the pattern with more segments. So `/o/cards/login` is the first route's and
  `/en/cards/deck-1` is the second's. The Go mux still routes the whole app; only the handful of
  patterns it turns down are dispatched by the kit, which answers them the same way — same
  middleware chain, same CSRF, same `PathValue`, `HEAD` through the `GET` handler, 405 with
  `Allow`, trailing-slash redirect. Registering the same pattern twice is still a panic: that is
  a bug in the generated file, not a conflict.

## 0.126.0 — 2026-09-13

Spec 147. Closes [#206](https://github.com/emersonjoe/trilha/issues/206),
[#208](https://github.com/emersonjoe/trilha/issues/208).

### Added

- **`auth`: `Update` writes to the session that is already open.**
  `sso.Update(c, func(u *auth.User) { u.Extra["brand"] = colour })` reads the stored session,
  applies the function, writes it back and leaves the new value on the request — so `User(c)`,
  `auth.Tenant(c)` and the audit actor below that line already read it. It does **not** rotate
  the `SessionID`, does **not** redirect and, with a `Store`, does **not** send a `Set-Cookie`:
  the cookie carries only the identifier and the identifier has not changed. Until now the only
  door that wrote a session was `Login`, which rotates the identifier and redirects — right for a
  login, wrong for a change in the middle of a POST — and what `Session` and `User` answer is a
  copy, so mutating it persisted nothing. An application that caches in `Extra` something that
  can change *during* the session — the organisation's brand, the plan, the permissions — had to
  choose between paying a round trip per page and showing the old value until the next login. It
  takes a function and not a `*User` so the read-modify-write does not straddle the request:
  the function runs on the session as the store has it right now. No session is `ErrNoSession`,
  or the store's own error, and never a redirect. `SwitchTenant` is now this same call with an
  audit line.
- **`auth`: the verified ID token reaches the login, through `Options.OnLoginToken`.**
  `OnLoginToken: func(c *trilha.Ctx, u *auth.User, t *auth.IDToken) error` runs inside
  `Callback`, after `OnLogin` and before the session is written, with `t.Raw` (the compact JWS as
  the provider signed it) and `t.Claims` (already checked: signature, issuer, audience, nonce,
  expiry). It is what an app that is the **front of an API that already exists** was missing: the
  backend is the one that issues the application's session and holds the account rules, and the
  correct way to ask it is to hand over the ID token and let it verify the token against the
  provider's JWKS — the provider stays the anchor of trust and no new shared secret is born.
  `t.Claims.All` also answers "I need a claim the kit does not map" (`hd`, `groups`, one of your
  own) with no change to `Provider`. The token is **not** stored anywhere: in `User.Extra` it
  would travel in the browser's cookie with the session's lifetime rather than its own, which is
  why there is no `KeepIDToken` option — forward it, trade it for what your backend issues, and
  keep that. `OnLogin` is unchanged and still runs on both doors; `Login`, which has no provider,
  never calls `OnLoginToken`.

## 0.125.0 — 2026-09-13

Spec 146. Closes [#205](https://github.com/emersonjoe/trilha/issues/205),
[#207](https://github.com/emersonjoe/trilha/issues/207),
[#209](https://github.com/emersonjoe/trilha/issues/209).

### Added

- **`trilha client`: the generated client hands over the HTTP response.**
  `New(base, WithResponse(func(context.Context, *http.Response)))` runs once for every response
  that arrives — including the ones that become an `*Error` — with its status and its headers.
  It is what an API authenticated by **cookie** was missing: the credential comes back in a
  `Set-Cookie`, and the operation that produces it is the login. The hook takes the context of
  the call, so the collector belongs to the request; a `http.CookieJar` on the `http.Client`
  belongs to the process, and would send one person's credential on the next person's call. The
  same hook reads the `ETag` or the `Location` of a `POST` that creates and the `Link` of a
  paginated answer. The body is not part of the deal: it belongs to the operation, which returns
  it decoded. The recipe [An app in front of an existing
  API](https://trilha.dev/cookbook/existing-api) has the login by cookie in full.

### Fixed

- **`trilha client`: the tag stopped being cut off the middle and the end of a method's name.**
  The cut that turns `list_documents` in the tag `documents` into a short name happened in four
  positions — prefix and suffix, of the tag and of its singular — and three of them changed what
  the name says: `obter_resumo_dos_idiomas` in the tag `idiomas` became `ObterResumoDos()`, a
  preposition with no object, and `responder_card` in the tag `cards` became `Responder()`,
  which does not say what is answered. Both compile and stay exported, so nothing warned. Now
  the tag falls only when it is the exact prefix of the name, on a word boundary, and that cut
  is a line of the report. Everything else keeps the whole name, repetition included:
  `Documents.ListDocuments()`, `Idiomas.ObterResumoDosIdiomas()`, `Cards.ResponderCard()`.
  **Regenerate** (`trilha client …`) and the compiler will point at each call to rename; the
  names in `examples/` moved in this release for the same reason.
- **`trilha client`: a field that is `required` and nullable is a pointer, and is not
  `validate:"required"`.** `"type": ["string", "null"]` (3.1), `nullable: true` (3.0) and the
  `anyOf` of Pydantic all become `*string`, `*int64`, `*Vinculo`, so `null` has a way of being
  said — without the pointer it decoded to the zero value, and an `["integer","null"]` whose
  zero means something lost the difference in silence. And `required` leaves the `validate` tag,
  because over a pointer it means "not nil": the struct used to say that `"primary": null`, an
  answer the document itself declares legitimate, is invalid. The other rules (`min`, `max`,
  `email`, `url`, `oneof`) stay; a slice, a map and a `json.RawMessage` are left alone, because
  `nil` already says null there.
## 0.124.0 — 2026-09-12

Spec 145. Closes [#232](https://github.com/emersonjoe/trilha/issues/232).

### Added

- **External subcommands.** A command the CLI does not know is looked up as `trilha-<name>`
  on the `PATH` and run with the rest of the line, stdin/stdout/stderr attached, exiting with
  its code — the way `git` finds `git-lfs`. `trilha spec task next` is `trilha-spec task
  next`; `trilha runner run TASK-3` is `trilha-runner run TASK-3`. A name with a separator or
  a dot is never looked up, and a name nobody installed is still "unknown command". The child
  gets `TRILHA_PARENT_VERSION`.
- **Three Learn chapters on agentic development**, after *AI and agents*, both locales: the
  protocol ([trilha-spec](https://github.com/emersonjoe/trilha-spec) — `.trilha/`, tasks with
  acceptance criteria and checks, the dependency graph, evidence, MCP), the runner
  ([trilha-runner](https://github.com/emersonjoe/trilha-runner) — worktree per task, the
  `exec`, `ai` and `echo` drivers, verification, evidence) and the control plane
  (trilha-cloud — projects, queue, fleet, audit, and the three-route contract a control plane
  of your own must speak). Each ends with a challenge and its solution, on the agenda of the
  trail.

### Fixed

- Two in-process tests of `cmd/trilha` compared the CLI's output against hardcoded English
  text without pinning the language: `TestMetricsItemLooksAtTheEndpoint` reads the package's
  `lang` variable directly (fixed once from the environment before any test runs, so
  `t.Setenv` cannot reach it) and the new `TestExternalSubcommand` execs a fresh binary (which
  does read `TRILHA_LANG` from its own environment). Both passed in CI, where the runner's
  locale is English, and both failed on a developer machine whose shell locale starts with
  "pt" — the same value `detectLang` treats as an explicit choice of Portuguese. Found while
  releasing this spec.

### Changed

- **The build cache moved to `.trilha/cache/`.** `trilha dev` and `trilha export` used to
  compile into `.trilha/` and the dev server rewrote `.trilha/.gitignore` with `*` on every
  start — which hid the whole directory from git. `.trilha/` is now the trilha-spec
  protocol's directory (specs, tasks, agents, evidence: committed), and only `.trilha/cache/`
  (this framework's binaries) and `.trilha/runs/` (the runner's worktrees) are ignored: the
  scaffold's `.gitignore`, the repository's own and the `audit` message say so. An existing
  project keeps working with `.trilha/` in its `.gitignore`; the one that adopts the protocol
  swaps the line, and `trilha-spec doctor` points it out.

## 0.123.0 — 2026-09-12

Spec 144. Closes [#194](https://github.com/emersonjoe/trilha/issues/194).

### Documentation

- **New cookbook page: "The management app in one afternoon"** (`/cookbook/admin-app`, pt:
  `/pt/receitas/app-administravel`). What `trilha new --template app` writes, in seven steps
  with the real output of every command: the tree and the `// trilha:add` markers in
  `app/setup.go`; the first run (`TRILHA_SECRET`, `ADMIN_EMAIL`/`ADMIN_PASSWORD`, the first
  organisation); the permission matrix and a folder of your own guarded by it; the eight
  screens the template ships and the four recipes it does not; `trilha generate crud` for your
  own entity, with and without a database; the tenant filter and what `trilha audit` counts;
  and the production checklist. The page is listed in the cookbook index and in
  `learn/examples.md`, both locales.
- The page's Go blocks live in `examples/cookbook/adminapp.go`, so they compile with the rest
  of the repository like every other cookbook snippet.
- `auth.Tenant`'s doc comment showed `db.QueryContext(c, ...)`, which does not compile —
  `*trilha.Ctx` is not a `context.Context`. It is `c.Context()`.

### Fixed

- `trilha generate crud` into a folder closed by a `middleware.go` printed the message key and
  a Go formatting dump — `crud guard helper` followed by `%!(EXTRA string=...)` — because the
  two keys it uses were never added to the CLI's message table. Both are there now, in English
  and Portuguese, and a test walks `cmd/trilha` for every key passed to `t()` so the next
  missing one fails the build instead of reaching a terminal.

## 0.122.0 — 2026-09-12

Spec 143. Closes [#193](https://github.com/emersonjoe/trilha/issues/193).

### Documentation

- **Seven cookbook pages now point at the `trilha add` recipe that already writes what they
  teach by hand**: `database` → `store`, `sessions` → `login`, `uploads` and `files` → `blob`,
  `email` → `mail`, `tasks` → `tasks`, `webhooks` → `webhooks`. Each page opens with an "Or:
  `trilha add <recipe>`" section — the real output of `trilha add <recipe> --dry-run`, what
  the command writes, and what the page teaches beyond it — in English and in Portuguese.
- `cookbook/index.md` (pt: `receitas/index.md`) gains a Recipe column, and two rows the table
  was missing entirely: Background tasks (`/cookbook/tasks`) and Webhooks
  (`/cookbook/webhooks`).
- `reference/cli.md#trilha-new`: a `--with` example with more than one recipe
  (`trilha new loja --with login,blob,mail`), and the note that it replaces the `--template
  app` default list rather than adding to it. `#trilha-add`: `Needs` named as the mechanism
  five recipes (`approvals`, `permissions`, `profile`, `tenant`, `users`) already used to
  refuse when the recipe they depend on is missing.

## 0.121.0 — 2026-09-12

Spec 142. Closes [#192](https://github.com/emersonjoe/trilha/issues/192).

### Documentation

- **A second chapter about the kit: [Ready-made screens](/learn/ui-screens)** (pt:
  `aprender/telas-prontas`), right after the catalogue. `learn/ui-kit.md` documents thirty
  components one at a time; this one builds a single screen — the orders console of an
  internal app — in the order somebody actually writes it: `ui.Shell` and `ui.PageHeader` for
  the frame, four `ui.Stat` with a `ui.Sparkline` on top, a `ui.DataTable` whose whole state is
  in the URL (`trilha.ListParams`, with `Restrict` before the repository sees `Sort`),
  `ui.Empty` for the filter that matched nothing, `ui.Defer` for the query that takes two
  seconds, `ui.Preview` for the file a row opens, `ui.Steps` with `Ctx.Draft` for the form that
  takes three screens, `ui.Status` over a `trilha.Enum` declared once, and `ui.On` for the one
  cell that changes with nobody clicking. Each section links the live demo of the piece and its
  reference page, and the chapter ends with a challenge and its solution, like the others.
- **The code of the chapter compiles**: every Go block is a declaration of
  `examples/cookbook/screens.go`, and a site test checks that it still is — the same rule the
  Cookbook has had since spec 038.
- `learn/ui-kit.md` ends with the link to what comes next, in both locales.

## 0.120.0 — 2026-09-12

Spec 141. Closes [#191](https://github.com/emersonjoe/trilha/issues/191).

### Documentation

- **Twelve new live demos for the kit's pattern screens** — the third and last of the demo
  issues; spec 139 covered layout and navigation, spec 140 covered data and charts. Unlike
  those two, these twelve live inside the chapter that already documents each component —
  `reference/observability.md`, `reference/auth.md` (three: API keys, usage, permissions),
  `reference/app.md` (settings), `reference/approval.md`, `reference/task.md`,
  `reference/webhook.md`, `reference/ui.md` (deadlines and connections, where the prose already
  goes beyond the catalog row) and `reference/ctx.md` (flashes and CSV errors together, the way
  an import screen actually answers) — not in `learn/ui-kit.md`, because that is where an app
  already reads about the screen a `trilha add` recipe writes. Each demo with a recipe names it
  (`trilha add audit`, `api-keys`, `permissions`, `settings`, `approvals`, `tasks`, `webhooks`,
  `connections`) with a link to [`trilha add`](/reference/cli#trilha-add); `DeadlineCards` and
  `VersionList` say plainly that they have none — `trilha.Deadlines` and `trilha.Versioned[T]`
  are runtime primitives, not a recipe's output. The tasks demo seeds a `task.Memory()` store
  directly instead of running a task through a worker, so the page shows a real running, a
  real finished and a real failed task without a goroutine racing the render.
- **`reference/ui.md` links a demo next to the row or the section it documents**, in both
  locales.

## 0.119.0 — 2026-09-12

Spec 140. Closes [#190](https://github.com/emersonjoe/trilha/issues/190).

### Documentation

- **Eight new live demos for the kit's data and chart components** — the second of three demo
  issues; spec 139 covered layout and navigation, and the pattern screens are the third.
  `learn/ui-kit.md` (and its `pt` mirror) now show `DataTable` working over `ListParams` —
  ordering, search and pagination all in the URL — the pair of empty states side by side (no
  rows at all vs. a search that matched nothing, the distinction `ListState.Empty` exists
  for), `Tree`/`TreePicker` over a three-level plan, `Combobox`, `SearchBox`/`SearchResults`
  over a real `trilha.Search` with `trilha.SearchMemory()`, the eight formatters
  (`Date`/`Relative`/`DateOnly`/`TimeOnly`/`Bytes`/`Duration`/`Number`/`Decimals`) rendered
  once in English and once in `pt-BR` side by side in one table, a four-card panel of
  `Stat`/`Bars`/`Sparkline`/`Donut`, and the real `data-trilha-poll`/`data-trilha-on`
  attributes of a cell that refreshes itself. Three of the eight need `Config.Locale` to say
  the right word, so their `Node` renders through a real `*trilha.App` and captures the `Ctx`
  from inside the handler — the same trick `ui/format_test.go` already uses to test the
  formatters, reused here to render a demo instead.
- **`reference/listings.md`, `reference/charts.md`, `reference/live.md` and `reference/ui.md`
  link a demo next to the row or the section they document**, in both locales.

## 0.118.0 — 2026-09-12

Spec 139. Closes [#189](https://github.com/emersonjoe/trilha/issues/189).

### Documentation

- **Fifteen new live demos for the kit's layout and navigation components** — the first of
  three demo issues; the other two cover data/charts and the pattern screens. Before this,
  `site/internal/demos/kit.go` carried six demos (buttons, form, card, dialog, table,
  pagination) and everything shipped since 0.6x only had a row in `reference/ui.md`'s
  catalogue. `learn/ui-kit.md` (and its `pt` mirror) now show `Shell`+`PageHeader` (the frame
  of an internal app, with the active nav item), `Breadcrumb`+`Avatar`, `MenuTrigger`/
  `MenuItem`, `Collapsible`, a dedicated `Tabs` demo, `Grid`/`Row`/`Stack`/`Separator`,
  `Skeleton`+`Progress`, `Kbd`+`Code`, `Status`, `Empty`/`EmptyError`, `Steps`, `Defer`,
  `Preview`, `Confirm` and `Indicator`/`Spinner`/`NoTransition`, each with the exact Go code
  beside the rendered result — the same `@demo` mechanism the six existing ones already use,
  no new route per demo.
- **`reference/ui.md` links a demo next to the row it documents**, in both locales, so the
  catalogue is no longer a dead end for anything covered by a demo.
- `site/public/site.css` gained one rule scoping `ui.Shell`'s `min-height: 100dvh` to a
  sensible height inside a demo card — the frame is meant to fill an app's viewport, not the
  documentation site's.

## 0.117.0 — 2026-09-12

Spec 138. Closes [#188](https://github.com/emersonjoe/trilha/issues/188).

### Documentation

- **A test that keeps the reference from falling behind the code.** `api/current.txt` already
  guards one side of the promise: a symbol that enters or leaves the public surface shows up in
  the diff. The site had no such guard, so every release added API and the pages that were never
  written were nobody's failure. Two tests in `site/internal/docs` now fail listing what is
  missing, the way `TestNoExternalDeps` names the dependency that got in:
  `TestReferenceCoversAPI` wants every symbol of `api/current.txt` written **as code** — a fenced
  block or a backtick span — on at least one English page and at least one Portuguese page, and
  `TestUIKitCatalogue` wants every exported `func` of `ui/` in the catalogue of
  `reference/ui.md` in both locales. A symbol an application never writes goes into
  `documentedElsewhere` with the reason beside it; today that list has one entry.
- **The backlog it found is closed: 102 symbols and 18 components.** The kit catalogue gained
  `Shell`, `PageHeader`, the charts (`Stat`, `StatHint`, `Sparkline`, `SparklineTitle`, `Bars`,
  `Donut`, `ChartTitle`), `Inbox`, `InboxBadge`, `PolicyGrid`, `TaskTable`, `TaskProgress`,
  `WebhooksPanel`, `Empty`, `EmptyError`, `Status` and `TimeOnly`, each with the link to its own
  chapter when it has one — the catalogue is where people look, even for a component explained
  elsewhere.
- **What each package page gained.** The `approval` state constants and `MayDecide`, `Expire`,
  `ErrNotYours`, `ErrUnknown`; the grid methods of `auth.Policy` (`LevelOf`, `RolesSorted`,
  `ModuleNames`, `LevelNames`), `auth.UsageStore` and `auth.Claims`; the delivery header
  constants of `webhook` and `ErrUnknownEvent`; the wire types of `ai` (`Choice`, `ToolCall`,
  `ToolDef`, `FunctionDef`, `Tool.Def`) and its defaults; the whole `blob` package — `NewDisk`,
  `NewMemory`, `S3`, `Presigner`, `PutBytes`, `Keys` — in the files recipe; and in the framework
  itself the CSRF name constants, `StatusPass`/`StatusFail`, `AuditSink`, `Bag`, `RouteKind`,
  `LinkStore`, `VersionStore`, `SearchResult`, `SnippetPart`, `EnumValue`, `SchemaOption` and the
  masking methods of `Secret`.
- **`trilha.Limiter` and `App.RunShutdown` got a paragraph**, because both exist for a case a
  table row cannot state: a token bucket keyed by something that is not an address — an API key,
  a tenant, a mailbox — and a shutdown a test can trigger, since a flush nobody can call is the
  one that turns out to be broken in production.

## 0.116.0 — 2026-09-12

Spec 137. Closes [#187](https://github.com/emersonjoe/trilha/issues/187).

### Documentation

- **A Cookbook recipe for an agent that acts on your data** — `/cookbook/ai-agent`, and
  `/pt/receitas/agente-de-ia` in Portuguese. The chat recipe put a conversation in the app;
  this one answers the questions of the second day, when the assistant starts doing things:
  how it reads your data without seeing everything, what it may do alone and what waits for a
  person, how you see afterwards what it did, and how you test it without spending a call.
  Eight steps over a small domain — orders and customers — with every Go block compiled from
  `examples/cookbook/aiagent.go` and its test.
- **Tools that read what the caller may read.** The request lives in the closure, so the
  customer is never an argument the model can change: the search tool queries a
  `trilha.Search` index whose tenant is the customer, and the read tool *calls the app's own
  API route* instead of declaring it a second time — `App.Probe` runs the route's chain
  without running the handler, so a caller who may not reach it gets a tool that says no, and
  `trilha.WithVia(req, "agent")` makes the audit record say how the call arrived. It is
  `cookbook/api-as-tools` seen from the agent's side, and that recipe now points here.
- **A write with a person in the middle.** "Cancel the order" opens an `approval.Request`,
  answers the model that it asked and changes nothing; the order only changes in the
  `On(kind, fn)` hook, after somebody decides in `ui.Inbox`. The test proves it: the store
  does not move, the queue grows, and the model reads back the truth.
- **What it did, on the screen and in the trail.** Triage hands off to billing with
  `Handoffs` (and the page says when `Chain`, `Parallel` and `AsTool` are the better answer);
  `ui.ChatOpts{Steps: true}` shows `tool_call`/`tool_result` as they happen; one wrapper
  around every tool writes a `c.Audit` line, and the run's `Usage` is one more line on the way
  out — with the hand-written `RunStream` route for when a streamed answer needs it too.
- **A test with no key and no network**, from a scripted provider that answers tool calls in
  order, plus `MaxTurns` as the belt; and the same set of tools exposed with `mcp.NewServer`
  in one route, for an agent that is not this app's.
- **A runnable demo at `/demos/ai-agent`** (and `/pt/demos/ai-agent`): a whole run — the
  handoff, the tool calls, the request that lands in the queue and the buttons that decide it
  — scripted in the browser, so the static site shows it with no API key.
- `learn/ai-and-agents` §§ "Agents" and "Multi-agent" now point at the recipe in both
  languages.

## 0.115.0 — 2026-09-12

Spec 136. Closes [#186](https://github.com/emersonjoe/trilha/issues/186).

### Documentation

- **A Cookbook recipe for an AI chat inside your app** — `/cookbook/ai-chat`, and
  `/pt/receitas/chat-de-ia` in Portuguese. Learn taught the pieces (`ai.Serve`, `ui.Chat`)
  and `examples/assistente` is a whole application; what was missing was the path from zero
  to the screen with the decisions every app makes and no page wrote down: the key in the
  environment and the model, temperature and instructions in a `trilha.Settings` section an
  administrator changes without a deploy; the route as `ai.ServeOpts{HTML, Context, Page}`
  and what happens with JavaScript off; `ui.Chat` with the page's context in `ctx.*` fields;
  the history as the app's, with a store, a ceiling and the route that keeps it; a rate limit
  per visitor, an audit line per question, and the sentence the visitor reads when the
  provider answers 429 or times out; a test that runs in `make test` with no key and no
  network; and `ui.Assistant` as the same chat in the corner. Every Go block compiles:
  `examples/cookbook/aichat.go` plus its test.
- **Two things the recipe writes down because nothing else did.** `ai.ServeOpts.Context`
  should return *user* messages, not system ones: the history arrives from the browser, and a
  run drops every system message it finds there — which is what stops a page from being
  talked into new instructions. And a transcript that survives the page needs the two lines
  `ai.Serve` leaves no room for (read the store, write the turn), so the recipe shows that
  route beside the short one.
- **A runnable demo at `/demos/ai-chat`** (and `/pt/demos/ai-chat`), scripted in the browser
  like the assistant's: the component, the streaming client and the context the page sends
  are the real ones, so the static site answers with no API key and no network.
- `learn/ai-and-agents` § "A chat, ready-made" now points at the recipe in both languages.

## 0.114.0 — 2026-09-12

Spec 135. Closes [#168](https://github.com/emersonjoe/trilha/issues/168) and
[#178](https://github.com/emersonjoe/trilha/issues/178).

### Added

- **`ui.NavItem.IconNode` and `ui.EmptyOpts.IconNode`, an icon the kit does not carry.**
  `Icon` only ever accepted one of the kit's 31 embedded names, and panicked on anything
  else — no escape hatch for a document, a building, or any other icon a management app
  needs and the Lucide set does not have. `IconNode h.Node`, when set, wins over `Icon`:
  the app draws its own node (typically `h.Svg(h.Class("ui-icon"), …)`, so the kit keeps
  owning the size and the alignment) and `Icon` stays the shortcut for the common case.
  Additive: a `NavItem`/`EmptyOpts` that only sets `Icon` behaves exactly as before.
- **`ui.Cards()` and `ui.ListState.Cards`, a table row that becomes a card on a phone.**
  `ui.Table`/`ui.DataTable` only ever scrolled sideways below the sidebar's breakpoint,
  which pushes a table's last column — usually the row's actions — off screen on a
  narrow listing. `ui.Cards()` (the same modifier shape as `ui.Ghost()`/`ui.Sm()`) applies
  `.ui-table-cards`, which below 640px turns each row into a card, with the `<thead>`
  moved off screen by `clip-path` — reachable to a screen reader, unlike `display: none`.
  `ui.DataTable` applies it when `ListState.Cards` is `true`, and now writes `data-label`
  (the column's own `Label`) on every data cell regardless of `Cards`, so a hand-written
  stylesheet never has to duplicate a column's label to key the breakpoint off it. Off by
  default: a wide numeric table (a comparison, a statement) is sometimes still better
  scrolling.

## 0.113.0 — 2026-09-12

Spec 134. Closes [#176](https://github.com/emersonjoe/trilha/issues/176) and
[#180](https://github.com/emersonjoe/trilha/issues/180).

### Added

- **`auth.SessionListerContext`, the session list of a store that is somewhere else.**
  `SessionLister` had neither a context nor an error, which is fine for `MemoryStore` and
  wrong for the same store in Postgres. Implement `SessionsContext(ctx, subject) ([]*User,
  error)` — optional, next to `SessionLister`, the same shape as `StoreContext` — and
  `Sessions(c)` and `LogoutOthers(c)` go through it with the request's context, so the query
  honours the deadline and is cancelled when the browser hangs up. A `Store` that implements
  only `SessionLister`, `MemoryStore` included, behaves exactly as before.
- **`auth.Options.Audience`, for two publics in the same process.** Naming the public an
  `Auth` serves gives it a slot of its own in the `Ctx` and stamps the session with the
  audience (`User.Audience`). Empty — the default, and what an application with a single
  `Auth` wants — changes nothing. Turning it on in an application that is already running
  ends the open sessions once: they were written without an audience, and the `Auth` that now
  has one does not recognise them.

### Fixed

- **`Sessions(c)` and `LogoutOthers(c)` no longer swallow a store failure.** With a store that
  implements `SessionListerContext`, its error comes back instead of an empty list and
  instead of `nil`: the account screen stops drawing "no other sessions" over an outage, and
  `LogoutOthers` stops answering success without having ended anything — which was the worse
  of the two, because somebody who has just changed their password believed the old sessions
  were gone. Both callers already had to handle `ErrNoSessionList`, so there is no new path
  in the application.
- **Two `auth.Auth` in one binary no longer share the request's user.** The user of the
  request was parked under the package constant `"auth.user"`, so every `Auth` in the process
  wrote and read the same slot: a handler or a layout on one side calling the other side's
  `User(c)` got the person the other `Auth` had just let in, and the page was drawn with the
  wrong identity — silently, with nothing in the log. With `Options.Audience` each instance
  reads its own slot and refuses a session that belongs to another public, so a cookie of the
  same name or a shared `Store` is no longer a door between them. `auth.Tenant(c)` still
  answers for the session the request went through, and `Keys.User(c)` is unchanged.

## 0.112.0 — 2026-09-12

Spec 133. Closes [#173](https://github.com/emersonjoe/trilha/issues/173).

### Fixed

- **`AllowedHosts` in production no longer rejects liveness/readiness probes.** With
  `Config.AllowedHosts` set and `Env: Prod`, `checkHost` ran before every request, including
  the built-in health probe — but every infrastructure probe (Docker `HEALTHCHECK`, Traefik's
  `healthcheck.path`, kubelet's `livenessProbe`/`readinessProbe`, an ALB/NLB target health
  check) addresses the process by IP, never by a name in the list, so the probe's `Host` was
  always rejected with 400 and the container never went healthy. `/_trilha/health`,
  `/_trilha/health/live` and `/_trilha/health/ready` (or the configured prefix) now answer
  before `checkHost`, with any `Host`: the probe never reflects the `Host` back (no link, no
  cookie, no redirect, no Host-keyed cache), so a forged `Host` cannot turn it into an
  attack. Every other path — the app's routes, CORS, the metrics endpoint, a health route the
  app writes itself — is still checked exactly as before.

## 0.111.0 — 2026-09-12

Spec 132. Closes [#174](https://github.com/emersonjoe/trilha/issues/174) and
[#175](https://github.com/emersonjoe/trilha/issues/175).

### Fixed

- **`ui.Alert`: the title reads before the description, with or without an icon.** `Alert`
  built the `<h4>` of the title after the children the caller passed, so a description
  (`AlertDescription`) already among those children came first in the DOM — a screen reader
  read the explanation before the title it explains, and without an icon the CSS grid's first
  column, meant for it, sat empty on the title's row while the title itself fell to the row
  below, flush left. The title is now written right after the base class, before any child;
  `.ui-alert-title`, `.ui-alert-description` and `.ui-alert .ui-icon` also carry an explicit
  `grid-column`/`grid-row` in `ui.css`, so the layout no longer depends on source order at
  all — with no icon, the column reserved for it collapses to nothing instead of leaving a
  gap.
- **`ui.DataTable`: the filter button and the row count follow `Config.Locale`.** `ui.Date`,
  `ui.Number` and most of the kit already write `pt-BR` when the application asks for it;
  `DataTable` — the screen every management app repeats — kept `Submit(h.Text("Filter"))` and
  `"N results"` fixed in English, predating that habit. A `pt-BR` application now reads
  "Filtrar" and "1 resultado" / "N resultados", the same `word(pt, en, br)` pair `csv.go` and
  `settings.go` already use; English is unchanged.

## 0.110.0 — 2026-09-12

Spec 131. Closes [#167](https://github.com/emersonjoe/trilha/issues/167),
[#181](https://github.com/emersonjoe/trilha/issues/181) and
[#182](https://github.com/emersonjoe/trilha/issues/182).

### Added

- **`trilha migrate next`: a *Server Actions* section — the write surface of the application.**
  The analyzer knew the client signals and `'use client'`; `"use server"` appeared nowhere in
  it. In an App Router application that writes through Server Actions — the default shape since
  Next 14 — the report described correctly what every screen *draws* and said nothing about what
  it *changes*: measured on a real application, 57 exported actions in 15 files and zero
  `fetch(` in the pages, none of them in the report. The screens came back **A**, which is right
  about the shape and misleading about the size of the job. Now the report has a section of its
  own, with the same discipline as the others — what was found, where, and what it implies:

  ```markdown
  ## Server Actions

  What the screens write: 2 actions in 1 file. A Server Action has no URL — it is a function
  the form calls, and the `"use server"` is the whole contract. Here each one becomes a write
  handler (a `route.go`, or the `POST` of the page's own route) and a form that posts to it.

  | Action | Source | Screens |
  |---|---|---|
  | `registrarResposta` | `lib/actions.ts:3` | `/estudo` |
  ```

  The directive decides the scope, the way Next defines it: at the top of a file every exported
  function is an action, and inside a function body only that one. The class cell carries the
  count — `A — no island signal · 2 server actions` — so the **A** is not read as "nothing to
  do", the generated doc comment lists the actions of its screen by file and line, and
  `trilha migrate next <dir> --actions` prints that table alone and writes nothing, which is the
  list whoever writes the contracts starts from. An action is not an island signal: it is the
  opposite of JavaScript in the browser, and it does not change the class.

- **`trilha migrate next`: media capture is **C**, playback is **B**.** A screen that records
  voice — `getUserMedia`, `new MediaRecorder(`, `SpeechRecognition`, `new AudioContext(` — has
  no `<canvas>` and may have no handler at all, so it came back **A**: a form. A device
  permission, a stream and an object with a life of its own are the purest case of the browser
  doing the work there is, and there is no post-redirect-get that replaces them, so the new
  `media capture` signal classifies it as **C**. Playing is not capturing: `new Audio(`, an
  `<audio>` or a `<video>` is an element the server draws, so `media playback` is **B**, which
  the kit covers without a bundle. A false positive costs one check; a false negative makes
  somebody port half a screen as a form before finding the microphone.

### Fixed

- **`trilha migrate next`: a module counts for the names the screen imported from it.** The page
  was classified by the signals of every module it imports, and not by the ones it uses: a
  screen that reads an invitation and sets a password — `import { entrarNoPortal, portalPublico
  } from "@/lib/portalApi"` — inherited the `upload` of a `portalUpload` it never calls and came
  back an island, with the reason pointing at a line that screen never runs. The import clause
  already says which names came in, so each module is now read as those declarations plus
  whatever they call inside the file, and the rest of it is somebody else's screen. The same
  rule applies at every hop: an import whose names are used nowhere in what is left is not
  followed at all. What the module does on its own account still counts — a function body runs
  when something calls it, but a top-level value (`const es = new EventSource("/api/chat")`) is
  evaluated the moment anything imports the file, so it belongs to every screen that touches it. A default or a namespace import (`import * as api`) names nothing, so there
  the whole module still counts and the reason says so — `upload (lib/portalApi.ts:19, whole
  module)` — which is the marker to look for when a suggestion seems too conservative. The line
  count beside each screen keeps counting the whole imported file: it is the file somebody is
  going to open, and reading by name is about whose work the behaviour is, not about how long
  the module is.

## 0.109.0 — 2026-09-12

Spec 130. Closes [#170](https://github.com/emersonjoe/trilha/issues/170) and
[#171](https://github.com/emersonjoe/trilha/issues/171).

### Fixed

- **`trilha client`: an optional query parameter sends its value, not the pointer.** Pydantic
  writes every `competencia: str | None = None` as `anyOf: [string, null]`, which this
  generator already turns into a `*string` — and then built the URL with
  `fmt.Sprint(p.Competencia)`, which for a pointer to a basic type prints the address
  (`0xc0000a1b40`) when it is set and `<nil>` when it is not. Both differ from `""`, so the
  guard that should leave the parameter out was always true: the filter travelled on every
  request, always with garbage in it, and a filter by that field could not work. The pointer is
  now read as what the document means by it — `nil` is the parameter left out, anything else is
  the value behind it, the empty string included, which is how you filter by the empty value —
  and the value is converted like every other type (`strconv` for a number or a boolean,
  `string()` for an enum). A nullable list — `tags: list[str] | None`, as common in a FastAPI as
  the string — is still a list: one parameter per element, none of them when it is nil, instead
  of `?tags=[a b]`. A field that is not a pointer keeps the rule it had: the zero value stays
  out of the URL.

  ```go
  since := "2026-09"
  page, err := c.Documents().List(ctx, api.DocumentsListParams{Since: &since}) // ?since=2026-09
  ```

- **`trilha client`: a multipart body declared by `$ref` is read as the form it is.** Reading
  the form from the schema arrived in 0.73.0, but a FastAPI never writes that schema inline: it
  declares a `Body_<operation>` component and points at it. The generator read the properties of
  the reference itself, found none, and fell back to the oldest shape it had — one file, in a
  field called `file`. So `files: list[UploadFile]` was **unreachable** from the generated
  client (the API answers `422 Field required: files`) and a `senha` beside the certificate
  vanished from the signature, neither of them with a word from the compiler. The `$ref` is
  followed now (and an `allOf` flattened) before the properties are read, so both spellings of
  the same body give the same client: one part per property, `array` of `binary` as
  `[]FilePart`, a scalar property as a text part. One binary property and nothing else still
  takes `(file io.Reader, filename string)`.

  ```go
  _, err := c.Documents().Import(ctx, api.DocumentsImportForm{
      Files:   []api.FilePart{a, b, c},
      Comment: "September batch",
  })
  ```

Regenerate with `trilha client`: an operation whose multipart body is a `$ref` changes
signature, and the compiler names every call that has to change. A client whose document has
neither shape does not change by a byte.

## 0.108.0 — 2026-09-12

Spec 129. Closes [#166](https://github.com/emersonjoe/trilha/issues/166) and
[#177](https://github.com/emersonjoe/trilha/issues/177).

### Fixed

- **`trilha client`: a tag that spells the name of a schema no longer redeclares it.** The tag
  `auditoria` and the schema `Auditoria` gave the same Go name to two different types, so the
  generated file had `type Auditoria` twice and did not compile — and the command still ended
  with `client.go written`, which left the news for the `go build` of whoever called the
  client. The group is the one that yields now, because the schema's name came from the
  document and the group's is the generator's invention: the type becomes `AuditoriaAPI`
  (`API2`, `API3`, if that is taken too) while the call stays `c.Auditoria()` and the query
  struct stays `AuditoriaListarParams`. The suffix exists for the compiler; nobody types it.
- **`trilha client`: names from the document become ASCII identifiers.** A tag is the label of
  a page, so every FastAPI written in Portuguese has `verificação de assinaturas` and `dados
  públicos (MCP)` in it, and the generator kept the accents: `c.VerificaçãoDeAssinaturas()`
  compiles, which is exactly why it went unnoticed until someone had to type it on a keyboard
  with no dead key, or grep for it in NFC and in NFD. The accented letter now falls to the
  letter underneath it — `DadosPublicosMCP`, `VerificacaoDeAssinaturas`, `FormularioExterno` —
  by the same rule everywhere: tag, schema, field, enum value, path argument. A field whose
  first letter carried the accent was not even exported (`área` had no ASCII byte to upcase),
  so `encoding/json` could not see it; it is `Area` now.
- **`trilha client`: the report names the identifiers it invented.** One line per renamed tag,
  next to the ones about schemas it could not type, and the document's own label stays in the
  comment of the group's type.

A client already generated from a document with no accented name and no collision does not
change by a byte.

## 0.107.0 — 2026-09-12

Spec 128. Closes [#169](https://github.com/emersonjoe/trilha/issues/169).

### Fixed

- **`trilha client`: a tag that spells the start of a word no longer takes that word apart.**
  The group's name is cut off the front of a method's name so that
  `Documents.ListDocuments` reads `Documents.List`, and the cut was literal: the tag `config`
  over `operationId: configurar_regra` left `urarRegra`, a method the caller's package cannot
  see. Nothing failed — an unexported method is valid Go, so the generated file compiles and
  the operation is simply missing from the client, which is how this reached a real migration
  and a hand-written wrapper. The cut now happens on a word boundary and nowhere else: what
  is left has to start a word of its own, so `configurar_regra` in the tag `config` stays
  `Config.ConfigurarRegra` while `config_reset` is still `Config.Reset`. Names are not
  recapitalized after the cut — `UrarRegra` is in neither the document nor anyone's head, and
  a generated client is worth the name you can recognize. No committed client changes: this
  only ever fired on the tag that is a prefix of the first word.

## 0.106.0 — 2026-09-11

Spec 127. Another part of [#115](https://github.com/emersonjoe/trilha/issues/115), which stays
open for the flags it still lists.

### Changed

- **The store `trilha generate crud` emits takes the request's context, and says "not found"
  with an error.** It was `List(q Query)` / `Get(id) (T, bool)`, and both halves of that had to
  change before any SQL could be written against it — the reason is recorded on the issue.
  Without a context a query goes on running after the person who asked for it closed the tab,
  and a listing with a search box is a scan per visitor who gave up; the route's deadline does
  not reach the database either. Without an error there is no way to tell a row that is not
  there from a database that is not answering, so an outage is served as a 404 — the one lie a
  screen must not tell. The interface is now
  `List(ctx, q) ([]T, int, error)`, `Get(ctx, id) (T, error)`, `Create`, `Update` and `Delete`
  the same way, with `trilha.ErrNotFound` for the row that is gone: the same error the store
  recipe answers with for `sql.ErrNoRows`, so the two implementations are indistinguishable
  from a screen, and a handler forwards it in one line. The memory store checks the context
  too, rather than taking a parameter it ignores. The screens, the memory store and the
  generated test all move with it.

### Added

- **`trilha generate crud <Type> --store sqlite|postgres` — the SQL half of the CRUD.** It
  writes `<type>_store_sql.go`, its test, and `migrations/NNNN_<table>.sql` with the table in
  the dialect asked for, numbered one past the highest on disk because name order is apply
  order. It is written **against the `store` recipe** the previous release added, which is what
  that recipe exists for: `store.Sortable` with `store.OrderBy` for the ordering that came from
  the URL, `store.Paginate` for the page ceiling, `store.Like` for the search box, `d.Arg(n)`
  for every value, `store.NotFound` for `sql.ErrNoRows`. Nothing a visitor types is ever
  concatenated into a statement. Without the recipe in the project the flag is a refusal naming
  `trilha add store`, before a single file is written: a generator that writes against a package
  that is not there hands somebody a project that does not compile.

  Three decisions worth recording. The **memory store is still written** — it is the reference
  implementation of the five signatures and the store a unit test gets without a database, and
  a compile-time `var _ TipoStore = (*TipoSQL)(nil)` keeps the two from drifting apart. The
  **`Provide` goes at the end of `Setup`**, after `store.Setup(a)`, because `store.DB` does not
  exist before it and a pool captured as nil fails on the first request — the exact failure the
  rest of this generator is written to avoid; a `Setup` that does not call the recipe is a
  refusal naming the line to add. And the **generated CRUD test skips without `DATABASE_URL`**:
  booting the app opens the database, and the driver behind it is a `go get` the project makes
  and the framework cannot make for it, so `trilha check` is green with no driver installed.
  What runs regardless is the generated store's own test, which needs no database because what
  it asserts is the statement that leaves — every attack string in `?sort=` comes back as the
  default ordering, the search box travels as an escaped argument, the page keeps its ceiling.

## 0.105.0 — 2026-09-11

Spec 126. The decision [#115](https://github.com/emersonjoe/trilha/issues/115) and
[#117](https://github.com/emersonjoe/trilha/issues/117) were both waiting on; neither closes
here, but what blocked them does.

### Added

- **`trilha add store` — the SQL database as a recipe.** Both issues stopped at the same
  question: what it means for a framework with no dependencies to own a DDL and a placeholder
  dialect. The answer is the one this repository already gives elsewhere — the store is an
  interface plus memory and the SQL lives in a recipe — carried one step further, so that the
  recipe owns the dialect, the migration convention and the runner, and a generator can emit
  against them. The framework stays standard library; the project picks its driver in one file
  with one import, and the recipe refuses to pick for it.

  Three of the four files it writes exist because of a way applications break, not because of
  convenience. `consulta.go` answers the `ORDER BY` that comes from the URL — the injection
  every listing invites, since an identifier cannot be a placeholder — by not building SQL out
  of input at all: what arrives selects a column from a table the code declared, and anything
  else falls back. It also caps the page size, because a limit nobody bounds is a way for a
  visitor to ask one query to read the whole table, and escapes `%` and `_` in the search box.
  `migrar.go` applies migrations in name order, one transaction each with its receipt, and adds
  the two things a loop over the files does not: a checksum, so a migration edited after it was
  applied is refused by name rather than leaving every environment with a different schema, and
  a lock, so two instances of a deploy booting together do not race on the same `CREATE TABLE`.
  `store.go` pings on open — so a wrong password fails the deploy instead of the first
  visitor — bounds the pool, and keeps the DSN out of errors, because the driver that cannot
  connect is exactly the one that puts the whole connection string, password included, into the
  message.

  The tests the recipe writes run against a fake `database/sql/driver`, which is what makes
  those claims checkable rather than stated: the assertions are about the statement that left,
  not the code that wrote it. Every attack string put through `OrderBy` comes back as the
  fallback; the migration's name and checksum travel as arguments and never appear inside the
  SQL. All standard library, so proving it costs no dependency.

## 0.104.0 — 2026-09-11

Spec 125. Closes [#172](https://github.com/emersonjoe/trilha/issues/172).

### Changed

- **`scripts/release.sh` says what it left behind, and can be run again to finish.** The two
  previous releases stopped at the same place: the credential in use could push a branch — the
  `main` merge included — and not create a tag, so `set -e` killed the script right after the
  one step that cannot be taken back. What was left was a merged `main`, no tag, no release and
  the issues still open, and the only thing on screen was a `curl` error. The order is not the
  problem and does not change: the tag comes after the merge so that a rejected merge does not
  leave a tag pointing at a commit nobody has. Predicting the failure is not available either —
  `git push --dry-run` reports success for a tag push that the real one refuses with 403,
  because it never reaches the authorisation of the ref write. So what changed is the cost of
  the failure. A trap that speaks only after the merge prints the commit `main` was moved to
  and the commands still missing; and a tag that already exists **at this commit** is now a
  step already taken rather than a refusal, so running the script again finishes the ritual.
  The same version pointing at a different commit is still refused, before anything is written
  to the remote. The release step asks `gh release view` first and edits instead of creating
  when it is already there, which also fixes a release published with an empty body — running
  the script again writes the notes into it.

## 0.103.0 — 2026-09-11

Spec 124. Closes [#164](https://github.com/emersonjoe/trilha/issues/164) and
[#165](https://github.com/emersonjoe/trilha/issues/165).

Both come from one migration off `go-oidc`, and both say the same thing from two sides: the
`auth` package was written for the session that fits in a cookie and the provider you trust
whole. Step outside either and something is lost quietly.

### Added

- **`User.EmailVerified`, `Claims.EmailVerified` and `Options.RequireVerifiedEmail`.** A
  provider answering with `email` is not saying the address belongs to this person; it says
  that with a second claim, `email_verified` (OIDC Core §5.1). Google — and any provider where
  somebody can type an address into a profile — sends it as false when nobody checked. That
  claim used to stop at `claims.All` and never reach `OnLogin`, so authorising by an allow-list
  of e-mails authorised whatever the person typed. Now the flow carries it, and
  `RequireVerifiedEmail: true` refuses such a login **before** `OnLogin` runs, so the
  application's own rule never sees an address it should not have. Off by default, because
  turning it on changes who gets in. Two details that decide the result: the string `"true"`
  counts, since providers send both forms and an app refusing unverified mail cannot depend on
  which one it is talking to; and an e-mail that came from `preferred_username` — the fallback
  for a provider that sends no `email` at all — is never verified, because a username is not an
  address anybody vouched for. `examples/sso` turns the option on, and a session written before
  the field existed loads as false, which is the safe value.
- **`StoreContext`, the session store that is somewhere else.** `Store` has no context and its
  `Load` has no error. For a map in this process that is right; for a table in Postgres it
  means the store cannot honour the request's deadline, cancel the query when the browser goes
  away, or carry the trace — `context.Background()` and a made-up timeout, on every
  authenticated request — and it means a database that is down is indistinguishable from a
  session that does not exist. Implement `StoreContext` as well and the flow uses it, the same
  optional-interface shape `SessionLister` already had here, so no existing `Store` breaks and
  `MemoryStore` stays as it is.

### Changed

- **A session store that fails is a 503, not the login page.** `Session` now tells the two
  apart, and `Require`, `RequireRole`, `RequireFunc` and `RequirePolicy` answer accordingly:
  `ErrNoSession` is the login, anything else is 503 with one `Error` line naming the cause.
  Sending everybody to the login because the database is down turns an incident into a login
  loop and hides it from every log. `Optional()` still renders the page as anonymous — that is
  what it is for — but it logs the failure instead of letting an outage read as everybody
  having logged out at once.

## 0.102.0 — 2026-09-11

Spec 123. Closes [#94](https://github.com/emersonjoe/trilha/issues/94).

The ruler's other half. `bench/agent` measured what an agent spends writing a screen; it
could not measure where a call went, because measuring that needs an API of its own
answering while the run happens — and the failure it catches is the one a migration makes
that still compiles.

### Added

- **The `api-call` scenario, and a service of its own.** A `Scenario` may now bring up what
  the project talks to (`Serve`), and the address reaches both the agent and the hidden test
  through the environment, so the agent tries against the same API the verification will ask
  afterwards. The task is the one every migration has: a listing that ran in the browser,
  read the API token out of `localStorage` and called the API from the tab. The naive port
  is the same thing with another name — an island doing `fetch`, or a token rendered into
  the HTML for a script to find — and both of those pass any test that only looks at the
  page. This one reads the call from the far side: the API records what arrived, and the
  hidden test asks it. What must be true is that no session means no call at all, that the
  `Authorization` that reached the API is the logged-in person's session token, that the
  token is nowhere in the HTML, that `?q=` travelled as the API's parameter instead of
  becoming a slice filtered in Go after asking for everything, that an `Authorization` the
  browser sent never gets forwarded, and that no JavaScript of the project's own was loaded.
  A last check covers what no request can show: the project has a file generated by
  `trilha client`, because a call can carry the right credential and still have been written
  by hand over a document that was one command away from being types.
- **`/painel/documentos` in `examples/local-login`.** The example had one of the two ways to
  an API that already exists — `Config.Upstreams`, for what the browser itself fetches. Now
  it has the other, which is what a listing uses: the API's `openapi.json` in the project
  root, the Go client `trilha client` generates from it committed beside `trilha_gen.go`, and
  a screen rendered on the server that reads the acervo through it. The credential travels in
  the `context` and goes out in each call's `Authorization`; the `Authorization` the browser
  sends is read nowhere, and the token never reaches the page. Without `API_URL` the screen
  says what is missing, like the rest of the example. It is also the proof the new scenario's
  bar is reachable: `TestApiCallEhAtingivel` runs the hidden test against this screen, because
  a bar nobody can clear does not tell a bad agent from an impossible test.

### Changed

- **`bench/agent/RESULTS.md` lists every scenario again.** It had been rendered last when
  there were four; `port-listing` and `api-call` are in it now, with the methodology saying
  what the service brought up for a scenario is and why it records what it receives.

## 0.101.0 — 2026-09-11

Spec 122. Closes [#156](https://github.com/emersonjoe/trilha/issues/156),
[#157](https://github.com/emersonjoe/trilha/issues/157),
[#158](https://github.com/emersonjoe/trilha/issues/158),
[#159](https://github.com/emersonjoe/trilha/issues/159) and
[#160](https://github.com/emersonjoe/trilha/issues/160).

Five findings from one real migration — a FastAPI with 110 operations and a Next.js project
with 20 routes — and every one of them is something the tools said wrong, not something they
could not do.

### Added

- **`Error.Fields` and `AsError` in the generated client.** A FastAPI answers validation with
  `{"detail": [{"loc": ["body", "email"], "msg": "..."}]}`, which used to become one sentence.
  Now it is also one message per field: the `loc` loses the part that only says where the
  value travelled — `body`, `query`, `path`, `header`, `cookie` — so the key is the name the
  form uses (`email`, `itens.0.valor`). `Fields` is a `map[string]string`, which is what
  `trilha.FieldErrors` is underneath, so the page that failed re-renders itself with each
  message beside its input in one conversion and no second copy of the API's rules.
  `AsError(err)` is `errors.As` without the variable. An answer that is not that shape leaves
  `Fields` nil and `Detail` exactly as it was.
- **`trilha client --verbose` and `--fail-on-untyped`.** An API written without
  `response_model` declares no schema for the answer, so every method gives back
  `json.RawMessage`: the client compiles and types nothing, and the only way to find out was
  to open the file. The command now ends with the count — `97/110 operations have no response
  schema` — `--verbose` names each operation, and `--fail-on-untyped` turns the count into an
  exit code for a CI that wants it to reach zero. The file is written either way. Those
  operations are on the count instead of on the per-schema report above it: ninety-seven lines
  saying the same thing was not a report.
- **The line in the migration report's reason.** `C — live svg (fluxos/FlowCanvas.tsx:12)`
  instead of `C — drawing`: the suggestion was always meant to be argued with, and now it can
  be, without opening the file.

### Fixed

- **`trilha client` refused a description with an accent in the wrong place.** The comment of
  a schema was cut at byte 107, and a `ç` that straddles it left a file the Go parser rejects
  — the command failed with `illegal UTF-8 encoding` and wrote nothing. The cut walks back to
  the start of a character now. Any document written in Portuguese hit this eventually.
- **A `<svg>` on its own no longer means "the browser is doing the work".** A logo, an icon, a
  chevron: `trilha migrate next` read the tag as a drawing surface and put four of twenty
  screens in **C**, the class that says "write an island", where a server-rendered form was
  enough. `<canvas>` and `getContext(` still classify by themselves; an `<svg>` needs
  something working on it — a `ref` on the element, `onWheel`, `requestAnimationFrame`, a
  drawing library — and a pointer handler or a chart library still classify on their own.
- **A client generated from a document with no multipart operation did not compile.** The part
  of the runtime that sends a form was emitted always, and `mime/multipart` was imported only
  when an operation used one, so `multipart` came out undefined in the client of every API
  that takes no file — which is most of them. Found while testing the count above.
- **`ROADMAP.md` said v0.41.0 with the framework on 0.100.0.** The summary at the top is back
  on the current version, and `scripts/release.sh` now refuses a release whose version the
  section does not name, the same way it already refuses a missing `CHANGELOG` section.

## 0.100.0 — 2026-09-10

Spec 121. Closes [#154](https://github.com/emersonjoe/trilha/issues/154).

### Added

- **`Auth.Sessions`, `Auth.LogoutOthers`, `Auth.LoginPath`.** `Sessions(c)` lists every open
  session of the signed-in user, the current one first, with `CreatedAt` and `LastSeen`;
  `LogoutOthers(c)` ends all but the current one and audits `auth.logout_others` with the count.
  Both need a store that lists by owner — the new `SessionLister` interface, which
  `MemoryStore` implements; a store without it answers `ErrNoSessionList` and the screen says
  so instead of pretending. `LoginPath()` is where `Require` sends an anonymous browser, so a
  page written by a recipe can redirect there whatever prefix the recipe was added at.
- **Recipe inserts that wait for another recipe.** `Insert.If` names a file that must exist for
  the line to go into `app/setup.go`, and `Insert.Imports` are added only when it does. Two
  recipes that tie together carry the same line under the same marker, each conditioned on the
  other's file, so the tie happens whichever is added second, once, and never with an import of
  a package the project does not have.
- **`trilha add tenant`: organisations as a real screen.** Create (the creator is a member),
  switch (refused for non-members and for a deactivated organisation), deactivate and activate
  back — nothing is deleted — the member count, and per-organisation settings: a
  `trilha.Settings` section per organisation, under its own key, drawn with `ui.SettingsForm`.
  Every action is audited.
- **`trilha add permissions`: roles below the grid.** Who has each role, a form that creates
  one (born with `leitor`'s grants), a button that removes one (refused while somebody still
  has it), and *what I can do* — the matrix from the viewer's side, module by module. With
  `users` present, the invite form offers the matrix's roles (`usuarios.Papeis = acesso.Papeis`,
  wired by either recipe).
- **`trilha add profile`: sessions and e-mail.** The sessions card lists where else the account
  is open and ends the others; a password change ends every other session before this one.
  Changing the e-mail is two steps — a one-use `c.Link` for an hour, sent to the **new**
  address, claimed under `/perfil/email/` by the same session — and is refused, with the reason
  on screen, while nothing can send it. With `mail` present, the confirmation goes out through
  `correio.Confirmacao`, wired by either recipe.
- **`--template app` is now the month one.** Beyond login, audit, keys and settings it adds
  `users`, `permissions` (under `/admin/`), `profile` and `tenant` (at the root, because they
  are about the person asking).
- Documentation: reference `auth` (sessions by owner) and `cli` (the template, the recipes and
  how they tie together) — in English and Portuguese; the `tenant` recipe's Portuguese words,
  which were missing.

### Fixed

- Recipe pages and tests hard-coded `/entrar`, which under `--template app` (recipes under
  `app/admin/`) was `/admin/entrar` and a 404; they now ask `sessao.Flow.LoginPath()`.

## 0.99.0 — 2026-09-10

Spec 120. Closes [#153](https://github.com/emersonjoe/trilha/issues/153).

### Added

- **`trilha.Connections`: the external services an application talks to.** A `Connection` is a
  name, a URL, an auth (`none`, `bearer`, `header`, `basic`), a `Secret`, fixed headers and the
  last test. `NewConnections(ConnectionsOpts{Store, Kinds, Timeout})` takes the kinds the app
  declares — each with the auths it accepts and a `Test` — and answers `List`, `Get`, `Save`,
  `Delete`, `Test`, `Client`, all by tenant and all audited (`connection.save`, `connection.test`,
  `connection.delete`, never with the secret). `Save` validates with `ValidateExternalURL`: a
  private, loopback or `.internal` address is refused in `Prod` and accepted with a warning in
  `Dev`; an empty secret on update keeps the previous one; `Authorization` is not accepted as a
  fixed header. `Client(c, id)` is an `*http.Client` with a timeout whose transport is the only
  place the secret is read — it puts on the credential and the fixed headers and refuses any
  request to a host other than the connection's, so a redirect cannot carry the token elsewhere.
  `TestHTTP(method, path)` is the ready-made test for APIs (any status below 400 passes).
  `ConnectionStore` is the interface; `ConnectionMemory()` the default.
- **`mcp.HTTPWith(url, client, headers)`** — the Streamable HTTP dialer over a client the caller
  built, such as a connection's; `mcp.HTTP` is now that with a default client.
- **`ui.ConnectionsPanel(c, conns, opts)`, `ui.ConnectionStatus`, `ui.ParseConnectionForm`.** The
  list grouped by kind with the badge of the last test, and the form with `ui.SecretField` — the
  secret is never in the HTML. Save, Test and Delete are `POST`s to one path with a hidden
  `_action`; no script needed.
- **`trilha add connections`** writes `internal/conexoes` with the kinds `api` and `mcp` (the MCP
  test dials the server through the connection's client and lists the tools), the `/conexoes`
  page with the three actions, and the tests. `trilha check` is green afterwards.
- Documentation: reference `connections`, the `ui` and `cli` and `mcp` pages, and the recipe
  *Talking to a third-party API* — in English and Portuguese.

## 0.98.0 — 2026-09-10

Spec 119. Closes [#152](https://github.com/emersonjoe/trilha/issues/152).

### Added

- **The API as MCP tools, without a second declaration.** `mcp.FromRoutes(app, opts)` publishes
  every API route under `/api/` (or `FromRoutesOpts.Include`) as a tool of a `*mcp.Server`: one
  per (method, route), named by the operation id of the OpenAPI document, described by the
  handler's own doc comment, with path, query and body flattened into one input schema. A call
  is the route — it runs through `app.Handler()`, chain included, carrying the caller's
  `Authorization`, `X-Forwarded-For`, `X-Request-ID` and `Accept-Language`; a `4xx`/`5xx` is a
  result with `isError` and the body as text, and the audit actor says `Via: "mcp"`. `tools/list`
  is per caller: each route is probed with the caller's headers and one that would answer
  `401`/`403` is absent, not refused. Pages, `OPTIONS`/`HEAD`, routes outside `Include` and
  multipart bodies stay out, with the reason in the log. The document lives at
  `app/mcp/openapi.json` (written by `trilha openapi -o`, embedded by the app) and
  `trilha check` now verifies every `openapi.json` under `app/` as it did the root one.
  `mcp.Preview` is the same plan without an app; `trilha mcp --from-routes [--include]` prints
  it. `examples/blog` serves its `/api` at `/mcp`.
- **`App.Probe`, `Ctx.Probing`, `App.Route`, `trilha.WithVia`.** `Probe(req)` runs a route's
  middleware chain without the handler and says whether the caller would get through; inside
  the chain `c.Probing()` is true, and the framework's guards honour it — `Config.RateLimit`
  and `trilha.Limit` take no token, `Keys.Require` records no usage and no touch, no security
  event and no request log are written. `Route(pattern)` returns one registered route as a
  copy. `WithVia(req, via)` marks how a request arrived, and `SetActor` writes it to
  `Actor.Via`.

## 0.97.0 — 2026-09-10

Spec 118. Closes [#155](https://github.com/emersonjoe/trilha/issues/155).

### Added

- **The assistant demo, runnable in the documentation site.** `ui.Assistant` shipped in 0.74.0
  with a reference and an authenticated example, but what it sells is behaviour — the link that
  becomes a panel, the answer arriving word by word, the page's context riding along, the
  fallback when there is no script — and none of that shows in a table of fields.
  [`/demos/assistant`](https://emersonjoe.github.io/trilha/demos/assistant) (and `/pt/demos/assistant`)
  put the real component over a small invoice screen. The model is a script that answers in the
  browser, in `ai.Serve`'s SSE contract (`text` events, one `done` with the rendered answer and
  the history); `ui.chat.js` reading it is the same file an application ships, so the demo is the
  component and not a mock of it. Without JavaScript the launcher is a link to the same
  conversation, a section down the page. The `Assistant` section of the `ui` reference links to
  it, in both languages.

### Fixed

- **A link that is a button now has the button's colour.** `.ui-body a { color: inherit }` beat
  `.ui-btn` on specificity, so the launcher of `ui.Assistant` — an `<a class="ui-btn">` — was
  painted with the page's ink over the primary background: dark on dark in every app using the
  kit's body. The rule now leaves `.ui-btn` links alone. Run `trilha ui` to take the stylesheet;
  the site and the examples in this repository already did.
- **The site's kit assets were behind the kit.** `site/public/ui.js` predated the launcher's
  `preventDefault` (spec 093) and `ui.css` predated the enum badge tones (spec 064); both are the
  kit's again, with `trilha ui`'s stamp, and `ui.chat.js` is there for the demo.

## 0.96.0 — 2026-09-10

Spec 117. Closes [#151](https://github.com/emersonjoe/trilha/issues/151).

### Added

- **`auth.KeyOptions.Usage`: who is using this key, where, and when they stopped.** It is the first
  question after a key is handed to a partner, and it is not a security question. The key already
  knew *who* called and when it was last seen; what this adds is the shape of the use — per key,
  method, route pattern and day.

  **Counting must not cost the request.** `Require` increments a bucket in memory after the answer
  is written — one map write under a mutex, nothing that can block on a network — and the buckets
  go to the store in batches. A flush that fails puts its counts back in the buffer, because losing
  them because a database was restarting is the exact failure the design is avoiding. The route is
  the pattern (`/documents/{id}`), never the concrete path: a counter per path is a counter with one
  row per request.

  Without a `Usage` store nothing changes, byte for byte, and `Keys.Usage` answers `ErrNoUsage`
  rather than an empty report — no data and no counting are different answers.

- **`Keys.Setup`, `Keys.Flush` and `Keys.Idle`.** `Setup` flushes on a timer and on shutdown, and
  sweeps `UsageKeep`; `Flush` is exported so a test asserting a count does not have to wait for a
  clock. `Idle` is the keys with no call since a date — the issue wanted that check in `trilha
  audit`, and it is here instead: that command reads code on somebody's laptop, and a check that
  cannot see production counters is a check that always says everything is fine.

- **`auth.UsageStore` and `auth.UsageMemory`.** Three methods — add, query, prune. Retention is a
  decision somebody makes, and a counter table nobody deletes from outgrows what it is worth.

- **`ui.APIUsage`, and the calls column of `ui.APIKeysTable`.** The totals, the shape by day drawn
  on the server with `ui.Sparkline`, and the table by route with the noisy ones marked. The column
  is a switch and not "draw it when some row has calls": zero on every key is exactly the answer
  somebody opened the screen for.

- **`App.RunShutdown`** runs the shutdown hooks now. A flush nobody can trigger is a flush nobody
  can check.

### Changed

- `trilha add api-keys` now counts and shows it: the recipe wires `Usage`, calls `Setup`, and the
  screen has the column and the panel.

## 0.95.0 — 2026-09-10

Spec 116. Closes [#149](https://github.com/emersonjoe/trilha/issues/149).

### Added

- **`trilha.Search`: one box over several kinds of thing.** The search in the top bar is the same
  in every internal application — one field, a handful of types, results grouped by type, a click
  that goes to the record — and what every application writes instead is one `LIKE` per type,
  copied, which then does not match "João" when somebody types "joao".

  Kinds are declared once, in the order the groups come back in. `Put`, `Delete` and `Reindex`
  maintain the index; `Query` answers it grouped, with a count per kind. A kind nobody declared is
  refused with a `Hint` that lists the ones that are, because a record indexed under a typo is a
  record that never turns up and nothing pointing at why.

  **The tenant is not optional**: a `Doc` with no `Tenant` inherits the one `SearchOpts.Tenant`
  answers and the query filters by the same — the filter nobody has to remember is the filter
  nobody forgets. **A denied module leaves no trace**: the kind disappears from the results, count
  included, because "3 people" shown to somebody who may not see people has already told them
  something.

- **`trilha.SearchTerms` and the snippet.** The tokenizer is exported so a store written for SQL
  folds the same way — two tokenizers that disagree are an index that cannot find what it wrote.
  The snippet comes back as `[]SnippetPart` and not as a string with `<mark>` in it: HTML built by
  the runtime out of a field somebody typed is an injection waiting for the first body with a
  `<script>`. The screen writes the tag.

- **`SearchStore` and `SearchMemory`.** Memory is the default and honest about it: every document
  is scanned, which is right for the thousands an internal application has. A table behind the same
  four methods — FTS5, `tsvector` — is the next step, and no screen changes: the store only matches
  and scores, so the grouping, the tenant, the module and the snippet cannot differ between stores.

- **`ui.SearchBox` and `ui.SearchResults`.** A GET form, so the query ends up in the address and a
  search can be sent to somebody, bookmarked and found again in the history; Ctrl+K and `/` move
  the focus to it, and without JavaScript it is still a form. The results are grouped by kind with
  a count, the matched words in `<mark>`, and an empty state that repeats what was searched.

- **`trilha add search`** writes the index, the `/busca` page and the tests, and leaves the one
  thing only the project knows: which records go in.

## 0.94.0 — 2026-09-10

Spec 115. Closes [#150](https://github.com/emersonjoe/trilha/issues/150).

### Added

- **`trilha.Deadlines`: what expires, when, and in which band.** Every application with a due date
  writes the same arithmetic — how many are late, how many fall in the next thirty days, which one
  is next, and what colour each band gets. `Deadlines` answers all of it from a list of
  `trilha.Deadline`, with the bands cumulative (`Within[30]` includes `Within[7]`), `Later` for
  what falls past the last one, `Next` for the nearest one still standing, and `ByKind` for the
  per-kind counts.

  **A deadline is a date, not an instant**: something due today is not late until today is over.
  Comparing two `time.Time` values directly is the bug this removes — it marks the morning of the
  due date as late, and nobody notices until somebody is called about a certificate that was still
  valid. Which day it *is* depends on where the reader is, so the zone is `DeadlineOpts.In` and not
  the machine's, and `Now` is a parameter so a deadline panel has a test.

- **`trilha.BusinessDays`.** A calendar that counts working days: `Add` walks n of them forward or
  back, `IsBusinessDay` answers for one date, and `DeadlineOpts.Business` counts the horizons in
  them. **The holidays are the application's** — that table changes by country and by year, and a
  calendar the framework guessed would be an arithmetic error nobody thinks to check.

- **`ui.DeadlineCards`, `ui.DeadlineList` and `ui.DeadlineBadge`.** The panel: the cards in the
  order of the horizons so they do not move between reloads, the list with relative dates and the
  same `ui-late` class the inbox uses, and the number beside a menu item. The overdue card only
  turns red when there is something to be red about, and an empty list draws an empty state instead
  of an empty table.

## 0.93.0 — 2026-09-10

Spec 114. Closes [#148](https://github.com/emersonjoe/trilha/issues/148).

### Added

- **`trilha.Versioned[T]`: a numbered history, publish, and go back.** Two different screens of
  the same application always end up writing this twice — a versions table, "the published one is
  frozen", and a button that goes back to version N.

  `Draft` opens the next version as a copy of the current one, `Save` writes into it, `Publish`
  freezes it and makes it the one everybody reads. **A published version does not change**: `Save`
  on one answers `ErrVersionFrozen` carrying the `Hint` that says to open a draft — the failure
  only reads as a bug without it. **`Restore` creates**: going back is a thing that happened, and
  a history that can lose an entry is a history nobody can answer questions with.

  Every write goes into the audit trail, and the value is stored as JSON, so a version written
  before a field existed still reads back — with that field at its zero value instead of an error.

- **`ui.VersionList`, `ui.VersionBadge` and `ui.Changed`.** The history as a table, newest first,
  with no JavaScript and no diff library: what changed is a list of field names, which is the
  honest half of a diff and the half somebody reads before opening a version.

## 0.92.0 — 2026-09-10

Spec 113. Closes [#147](https://github.com/emersonjoe/trilha/issues/147).

### Added

- **`approval`: the queue that waits for a person.** The `task` package runs what a machine can
  finish on its own; this is the other half — the queue every business application grows anyway,
  with the four things it always needs and that nobody writes the first time: an owner, a
  deadline, the reason written down, and who decided.

  `Open` records a request, `Decide` writes the decision **and checks who may make it** — inside
  the package, not on the screen, because a screen that hides a button is a screen and the address
  behind it is still an address. `On(kind, fn)` is where the application says what a decision
  means, and its error does not undo the decision: a person chose, and it is recorded. The
  deadline expires on a clock in the process, for the same reason the task package sweeps its own.

  Who holds which role is a function the application supplies: this package does not know how you
  authenticate, and a check it guessed would look like a guarantee without being one.

- **`ui.Inbox` and `ui.InboxBadge`.** A table and two forms, no JavaScript: the deadline written
  by `ui.Relative`, the late row marked, and the decision and the reason travelling in the same
  form — a reason typed into a field a second click discards is a reason nobody wrote. The badge
  draws nothing at zero, because a badge showing zero teaches people to ignore badges.

- **`trilha add approvals`** writes the package wired up, the screen, the middleware and the test.
  Building the queue inside `Setup` rather than as a package variable is not taste: the recipe's
  own test found it, because registering the same handler twice panics on the second test.

## 0.91.0 — 2026-09-10

Spec 112. Closes [#144](https://github.com/emersonjoe/trilha/issues/144); part of
[#117](https://github.com/emersonjoe/trilha/issues/117), which stays open.

### Changed

- **The `app` template uses the `login` recipe.** It used to ship a login of its own
  (`internal/session`, `app/login`), so asking for the recipe too — `new --template app --with
  login,users` — produced a project with two doors and a red test. Worse, the login was the only
  screen of the template that was not a recipe, which is why `trilha add users` (which needs
  `login`) did not recognise the one that was there.

  Now `trilha new --template app` is the skeleton plus `login` at the root and `audit`,
  `api-keys` and `settings` under `app/admin/`. Signing in is `/entrar`, leaving is `/sair`, the
  users table lives in `internal/usuarios`, and the template's `internal/store` keeps only the
  items it exists to demonstrate. **`trilha add users`, `permissions`, `profile` and `tenant` now
  work in a project made with the template** — which is what the admin issue asked for.

  **The demonstration account is gone.** The first administrator comes from `ADMIN_EMAIL` and
  `ADMIN_PASSWORD`, as the recipe does it, and the sign-in screen says which two are missing in
  dev. It was the last password this repository wrote into somebody's project.

  Projects generated by 0.70–0.90 are unaffected; they keep the login they have.

## 0.90.0 — 2026-09-10

Spec 111. Closes [#143](https://github.com/emersonjoe/trilha/issues/143).

### Fixed

- **The generated CRUD works under a closed folder.** `generate crud` promises screens that pass
  `trilha check` with no edit; that was true in an empty project and false where a beginner is
  most likely to use it — inside `--template app`, whose root `middleware.go` requires a session.
  The generated test answered 401, and what it read like was "the generator is broken".

  The generator now looks at what is above the destination. With a known way to open a session —
  the `login` recipe's `internal/sessao/sessaotest`, or the template's new
  `internal/session/sessiontest` — the test signs in first and goes on proving what it exists to
  prove. Without one, it carries a `t.Skip` naming the file that closes the folder: a Skip that
  explains beats a 401 that does not. The command says which of the two happened.

- **`Bind` matches a form field by the `json:` tag too.** This is the bug underneath the one
  above, and it was found by running the generated CRUD in a real project: a struct that came from
  an API carries `json:` tags and no `form:` tags, so a form that posted `nome` reached a binder
  that was looking for `Nome` — and `required` fired on a value somebody had just typed. The order
  is now `form:`, then `json:`, then the field name, which is what the JSON side already did.

## 0.89.0 — 2026-09-10

Spec 110. Closes [#145](https://github.com/emersonjoe/trilha/issues/145).

### Fixed

- **The generated CRUD shows what a person reads.** Three things it produced that nobody would
  show a user, all with the same shape: the generator knew less than the struct said.

  - **The `label:` tag is read.** It goes to the column and to the field alike; without it the
    label is still the field name split into words. An accent and a unit — "Retenção (anos)" — are
    not derivable from a field called `Retencao`, and the framework already teaches that tag (the
    `settings` recipe writes one, and `ui.Field` reads it through `SchemaOf`).
  - **A `bool` is Yes/No**, in the language asked for, as a badge: `true` on a screen is the name
    of a variable, not an answer.
  - **A `time.Time` the store stamps is back on the listing**, written by `ui.Date` — so it obeys
    the app's language and time zone — and stays out of the form, because a date somebody types by
    hand is a bug waiting. The generated `columns` became a function of the request for exactly
    that reason: a date belongs to whoever is reading it.
  - **A field the CRUD cannot draw yet is printed**, one line per field, beside the comment the
    file already carried. A field that disappears in silence is a field somebody looks for later.

## 0.88.1 — 2026-09-10

Spec 109. Closes [#146](https://github.com/emersonjoe/trilha/issues/146).

### Fixed

- **`trilha migrate next` writes the report beside the tree**, which is what the report's own
  first line promises. `--report` defaulted to `MIGRATION.md` relative to the working directory,
  so `--out /tmp/x/mig/app` put the skeleton there and left the report wherever the command was
  run from — in this repository's case, loose in the repository.

  With no `--out` nothing changes (`./MIGRATION.md` next to `./app`); an explicit `--report` still
  wins; and the command now ends by printing both paths in full, because where the two things
  landed is the one thing somebody asks afterwards.

## 0.88.0 — 2026-09-10

Spec 108. Closes [#116](https://github.com/emersonjoe/trilha/issues/116); part of
[#117](https://github.com/emersonjoe/trilha/issues/117), which stays open.

### Added

- **`trilha add tenant`: the column that must not be missing.** One column is the most common
  shape of multi-tenant, and forgetting it in one query is its most common bug — the report that
  shows another customer's rows, found by the customer.

  The recipe writes the organisations, **who belongs to which**, the screen that picks and
  switches, and the check the framework deliberately does not do: `auth.SwitchTenant` does not know
  what a membership is in your application, and pretending to would be a check that looks like a
  guarantee and is not one. Without that line the screen is a URL that moves anybody into any
  organisation.

  The screen asks for a session and **not** for a tenant: guarding the screen where the
  organisation is chosen with the rule that one must already be chosen is a loop with no way out.

- **That closes the list of recipes `#116` asked for**: `audit`, `api-keys`, `settings`, `login`,
  `users`, `permissions`, `profile`, `webhooks`, `tasks`, `mail`, `blob`, `share-link` and
  `tenant`. Every one of them is applied to the same fresh project by the CI, with `trilha check`
  on top — and each ships the test that proves what it wrote actually answers.

## 0.87.0 — 2026-09-10

Spec 107. Part of [#116](https://github.com/emersonjoe/trilha/issues/116), which stays open for
`tenant`.

### Added

- **`trilha add share-link`: the link that gives access without giving an account.** "Send the
  client a link so they can see it" is a monthly request, and the hand-written answer is always
  the same: a sequential id in the URL, no deadline, no use limit, still working two years later
  and guessable by adding one.

  The recipe writes the public route — **in a folder of its own, outside anything that requires a
  session**, because whoever opens the link is precisely whoever has no account, and a middleware
  guards its folder and everything under it. The file says that, and says the other three things
  that get written wrong: what travels in the token is an id and not a name (it is signed, not
  secret), the deadline is not optional, and counting uses costs storage while not counting costs
  nothing.

## 0.86.0 — 2026-09-10

Spec 106. Part of [#116](https://github.com/emersonjoe/trilha/issues/116), which stays open for
`share-link` and `tenant`.

### Added

- **`trilha add blob`: keeping a file somebody sent, and handing it back.** The feature that looks
  simplest and has the most traps — the client's filename becoming a path, the same file taking
  space three times, the `Content-Type` a browser executes, a listing pointing at a key that is no
  longer there.

  The recipe writes the store, the application's own table (the blob keeps bytes; knowing that a
  key is the attachment of order 12 is the app's job), the upload screen with its rules declared —
  an upload with no limit is a full disk waiting for a day — and the route that serves, through
  `Files.Serve`, so an HTML file somebody uploaded is not served as executable HTML on your domain.

  Running the recipe in a real project is what found its two bugs, again: a blob key has slashes in
  it (`ab/cd/<digest>`, so a bucket listing is not one folder with a million entries), so the route
  has to be a catch-all — a single-segment parameter answered 404 for every file — and ordering a
  listing by a millisecond clock does not order anything, so the listing is insertion order
  reversed.

## 0.85.0 — 2026-09-10

Spec 105. Part of [#116](https://github.com/emersonjoe/trilha/issues/116), which stays open for
`share-link`, `blob` and `tenant`.

### Added

- **`trilha add mail`: the file an application's messages live in.** The module has been there
  since 0.63.0 — layout, button, the plain-text half, SMTP, the dev mode that writes `.eml` files.
  What was missing is the ordinary part: one function per message, with a name, so a handler says
  *send the invitation* instead of building a multipart in the middle of a request. It is also the
  file somebody who does not write Go can be asked to read, which is where the wording gets fixed.

  The mailer is a package variable **on purpose**: it is what lets a test put a `mail.Outbox` in
  its place and assert on what was sent — the whole testing story of the module, with no
  container, no network and no fake SMTP. The test the recipe writes checks the recipient, the
  subject, the link inside the body (what breaks silently when a route is renamed) and that the
  plain-text half is not empty.

## 0.84.0 — 2026-09-10

Spec 104. Part of [#116](https://github.com/emersonjoe/trilha/issues/116), which stays open for
the recipes that are still to come.

### Added

- **`trilha add tasks`: the work that does not fit in a request.** Same case as `webhooks`: the
  `task` module has been there since 0.64.0 — queue, dedupe by key, retry, progress, `ui.TaskTable`
  — and somebody who needs it today writes a loose goroutine instead, which is the version that
  loses the work on the first deploy and that nobody can retry, because there is nothing to retry.

  The recipe writes the engine as a value the app provides (a suite that stands up one server per
  test gives each one its own), an example task with **four stages** — a progress bar with one
  stage says nothing — and the screen: a form that starts one, and the table that reads the state
  the work left behind. `Setup` sweeps what a previous process left hanging and hangs `Shutdown`
  on the app, so a deploy in the middle of the work waits instead of cutting it.

  The shipped test starts a task through the screen and polls the screen until it ends, which is
  exactly how a person uses it.

## 0.83.0 — 2026-09-10

Spec 103. Part of [#116](https://github.com/emersonjoe/trilha/issues/116), which stays open for
the recipes that are still to come.

### Added

- **`trilha add webhooks`: what the application announces to the outside.** The `webhook` module
  has been there since 0.65.0 — signed delivery, retry, backoff, `ui.WebhooksPanel` — and it is
  the case the issue describes exactly: somebody who needs it today only finds it if they already
  know it is there, and then still copies six files out of an example changing the module path by
  hand.

  The recipe writes the **closed list of events** (a typo in an `Emit` is then an error where it is
  written, not an event nobody subscribed to — which from outside is indistinguishable from a
  partner who is not listening), the deliverer wired to the app's `Env` (`http://` only in dev, a
  private address refused either way), and the screen: one GET, and a POST that is `Handle` in
  full, because register, revoke, retry and test are one form.

  It writes **no middleware**, unlike `users` and `permissions`: it cannot know how this project
  authenticates, and writing one that imports the `login` recipe would force it on somebody using
  OIDC. The file says to guard the folder, and so does the command's last line.

## 0.82.0 — 2026-09-10

Spec 102. Part of [#116](https://github.com/emersonjoe/trilha/issues/116) and
[#117](https://github.com/emersonjoe/trilha/issues/117), both of which stay open.

### Added

- **`trilha add profile`: the account screen, and only your own.** The smallest of the four
  screens that issue lists, and the one where the same bug is written most often — the form
  carries the id and the server trusts it.

  There is **no id on the screen**, in any form. It comes from the session, which is the only
  place that knows whose account is being changed; a form that carried it would be a form somebody
  edits, turning the profile screen into everybody else's profile screen.

  Changing the password **asks for the current one** even with a session open: a machine left
  unlocked for two minutes should not become an account somebody lost, and the current password is
  what the owner knows and whoever walked past does not. It then **ends the session** — signing in
  again is the proof that the new password is the one they meant. Ending the *other* sessions needs
  a store that can find them by owner, which the one in memory cannot; the file says so where that
  line goes.

  Changing an e-mail is deliberately not here: without confirming at the new address, changing an
  e-mail is changing owner.

## 0.81.0 — 2026-09-10

Spec 101. Part of [#116](https://github.com/emersonjoe/trilha/issues/116) and
[#117](https://github.com/emersonjoe/trilha/issues/117), both of which stay open.

### Added

- **`trilha add permissions`: the matrix, and who may change it.** It is the recipe that removes
  the most code from an application — with a matrix, the `if role == "admin"` spread over eighteen
  files stops being written — and the one whose pieces already existed and nobody found:
  `auth.Policy` and `ui.PolicyGrid` have been there since phase 5.

  It writes the policy as **data in one file** (modules, ordered levels, what each role has), the
  three functions that read it — the guard for a middleware, the question a page asks before
  drawing a button, and the save the screen calls — and the grid itself.

  The screen that edits the matrix is guarded **by the matrix**, not by a role written beside it:
  a permissions screen behind an if on the role is a matrix with one exception living outside it.
  And the save writes one line to the audit trail, because changing who may do what is exactly the
  action somebody asks about later.

  Like `users`, it needs `login` — it is the session that says which role somebody has — and says
  so before writing anything.

## 0.80.0 — 2026-09-10

Spec 100. Part of [#115](https://github.com/emersonjoe/trilha/issues/115), which stays open for
`--store`, `--tenant`, `--policy` and `--schema`.

### Added

- **`trilha generate crud` run a second time says what the struct grew.** The refusal to overwrite
  came in 0.68.0; what it said was only that the file exists, which whoever ran the command
  already knew. The reason they ran it again is that the struct has a new field.

  ```text
  $ trilha generate crud docs.Tipo
  already generated — nothing was written.

    Descricao is not in the listing
      add {Key: "descricao", …} app/tipos/page.go:21
    Descricao is not in the form
      add ui.Field("descricao", …) app/tipos/new/page.go:34
  ```

  It writes nothing and exits `0`: running it again is a normal thing to do, and what it prints is
  information. It does not add the field either — writing inside a file somebody has edited is
  overwriting with extra steps — it hands over the line and the place. With the struct unchanged
  it says that, in one line. Half a CRUD on disk is still the refusal that names the file, because
  that is a different problem.

## 0.79.0 — 2026-09-10

Spec 099. Part of [#118](https://github.com/emersonjoe/trilha/issues/118), which stays open for
the generated `docs/errors/` and the bench scenario.

### Added

- **`trilha audit` grew three checks — the ones that need no browser.** All three describe code
  that works: nobody makes a mistake, nobody sees an error, and the problem shows up when somebody
  outside notices it before you do.

  - **An event stream with nothing above it.** A route that opens `c.Stream()` with no middleware
    sends everything to whoever connects. The rule the audit applies is printed as it is — *no
    middleware above*, not *no authentication above*: it sees that there is a chain, not what the
    chain does, and saying otherwise would be guessing.
  - **`c.Audit` in a route with nothing above it.** The record exists and does not say who. A
    route that names the actor itself — `c.SetActor`, which is what an invitation link does for
    somebody who has no session yet — has already answered this, and is not warned about.
  - **A `string` field that comes from outside with no `max=`.** The request body has a ceiling,
    so this is not a way to exhaust memory: it is the column that refuses, in production, with the
    driver's message instead of the field's. A field with `oneof=` or `len=` is already bounded.

  Each names the routes or the fields that raised it, because a warning that does not say where is
  a warning nobody acts on.

### Fixed

- `examples/blog` capped the two `Corpo` fields, and `examples/local-login` names the actor when an
  invitation is accepted — the audit found both, which is what an example is for.

## 0.78.0 — 2026-09-10

Spec 098. Part of [#118](https://github.com/emersonjoe/trilha/issues/118), which stays open for
the static checks of `audit`, the generated `docs/errors/` and the bench scenario.

### Added

- **`trilha dev` sees what the browser sees.** Two of the errors that hurt most in the beginning
  never reached the terminal: the CSP refusal that leaves an iframe grey — explained in a console
  nobody opened — and the fragment that comes back as a whole page and ends up inside itself,
  which is a 200, so nothing errors anywhere.

  In dev the policy carries `report-uri` and `Reporting-Endpoints`, the supervisor answers at
  `/_trilha/csp`, and the refusal is printed with the fix beside it: the directive, the resource,
  the route, and what to do about it (`ui.Preview` for a frame, `c.Asset` for a script,
  `Security.CSPExtra` when it really is meant to be allowed). Both report shapes are read — the
  old `application/csp-report` and the Reporting API's array — because telling somebody to debug
  in another browser is not an answer.

  The kit's script reports the other one: when a `Poll`, `Defer` or `Swap` answer contains
  `<html`, it tells `/_trilha/report`, and the terminal names the route and says the route
  answered without looking at `c.Fragment()`.

  **None of it exists in production.** The extra directives are written only in dev, and the
  script reports only when `window.__trilha` is there — which the dev script writes and a built
  binary never does.

- **A `c.Flash` on a response that is not going anywhere warns, in dev.** The message would show
  up on the next navigation, out of nowhere, with nothing connecting it to the button that was
  pressed. The log says so on the spot, with the route and the two ways out: redirect after the
  change, or render it here with `c.Flashes()`. In production nothing changes — the message is
  still delivered, and a log line per flash would be noise.

## 0.77.0 — 2026-09-10

Spec 097. Closes [#112](https://github.com/emersonjoe/trilha/issues/112).

### Added

- **`trilha openapi` documents what the application sends, not only what it receives.** The
  document ends up with a `webhooks` section beside `paths`, which is where OpenAPI 3.1 puts it —
  and a document with only `paths` describes half of an integration.

  The events come from the calls to `Emit`, with the name written in the call and the body read
  from the payload by the same machinery that reads the body of a route: a struct that is already
  a component is referenced with `$ref` and not copied. The four delivery headers — the id that
  repeats across retries, the event, the timestamp and the HMAC signature — are described on every
  entry, so whoever integrates from the other side reads one document instead of your code.

  An `Emit` whose event name comes from a variable is not documented. A document cannot state a
  name that does not exist until the program runs, and the rule is printed in the reference so it
  can be argued with, like the rest of what this generator deduces.

## 0.76.0 — 2026-09-10

Spec 096. Part of [#116](https://github.com/emersonjoe/trilha/issues/116) and
[#117](https://github.com/emersonjoe/trilha/issues/117), both of which stay open.

### Added

- **`trilha add users`: the screen that names people.** Invite, change a role, deactivate,
  reset — and the page where an invited person sets their own password. It is the screen the
  other three of that issue wait for: permissions, organisations and profile are all about the
  same table of people.

  Every decision in it is one somebody gets wrong the first time. **Inviting creates the row with
  no password** and hands out a link, because an administrator who picks somebody's password is an
  administrator who knows it. **The token is stored as a hash**, worth 48 hours and one use, so a
  dump of what is kept is not a set of keys and a link found later is not a way in. **Deactivating
  does not delete**: the audit trail points at who did what, and a deleted row leaves the trail
  talking about an id that is no longer there. **The invitation page lives outside the guarded
  folder**, because whoever opens it has no session yet — putting it inside would send them to a
  login they cannot pass.

  It ships its own test, and the test walks the whole thing inside the project that received it:
  the folder refuses an anonymous browser (302 to the login) and an anonymous API call (401), the
  admin lists and invites, the link opens with no session, a short password is refused, the chosen
  one signs in, and the spent link answers 404.

- **`Needs` on a recipe.** `users` is the first recipe written on top of another — it adds a file
  to the package `login` wrote — so `trilha add users` without it refuses, names the recipe to run
  first and writes nothing. The field arrived with its first real consumer, which is the condition
  0.69.0 wrote down when it left the idea out.

## 0.75.0 — 2026-09-10

Spec 095. Part of [#116](https://github.com/emersonjoe/trilha/issues/116), which stays open for
the recipes that are still to come.

### Added

- **`trilha add login`: a session of your own.** It is the recipe the others wait for — a screen
  that invites somebody or changes their role is a screen about a table of people, and until this
  there was no table to be about. It writes the users table (e-mail, name, role, a PBKDF2 hash),
  the session with no provider, the sign-in screen, the way out, and two tests: one for the table
  and one that signs in for real against the project's own `newApp()`.

  **It writes no password.** `usuarios.New` reads `ADMIN_EMAIL` and `ADMIN_PASSWORD` from the
  environment; with neither, the table comes up empty, the log says so once and — in dev only —
  the sign-in screen says which two variables are missing. A recipe that seeded `admin`/`admin`
  into somebody's project would be a door left open by a tool they trusted, and the repository
  already has a place for toy credentials: the examples.

  A wrong password and an e-mail nobody has get the same answer and take the same time. Saying
  which of the two was wrong tells whoever is guessing that the account exists, which is half of
  what they came for.

  Like the other recipes it follows `--at`, so under `app/admin/` the screen posts to
  `/admin/entrar` and the session's `LoginPath` says the same — a form that posts to a 404 is the
  kind of mistake nobody sees until they press the button.

## 0.74.1 — 2026-09-10

Spec 094. No issue: the CI of 0.73.0 went red and the failure was the test's.

### Fixed

- **The webhook test advanced the clock too early.** `TestErroDoParceiroEsperaETentaDeNovo`
  waited for the second attempt to *reach the partner* and then moved the clock six minutes. The
  engine records the attempt's result a moment after the request arrives, and a clock that moves
  inside that window makes the next attempt be scheduled from the future — the third try never
  came due, and the test failed under `-race` about once in a run.

  Both tests now wait for the attempt to be *recorded*, which is the state their clock depends
  on. Nothing in `webhook` changed. `TestDepoisDeTodasAsTentativasDesiste` had the same race in
  its backoff loop without having failed yet, and was fixed with it: a known race left standing
  comes back as an intermittent failure on a worse day.

## 0.74.0 — 2026-09-10

Spec 093. Closes [#142](https://github.com/emersonjoe/trilha/issues/142).

### Added

- **`ui.Assistant`: the assistant in the corner, without turning the shell into an SPA.** The
  kit had the conversation inside a page; what every management app asks for is the other shape —
  a button fixed in a corner that opens a panel over the screen, mounted once for a whole
  authenticated area.

  ```go
  ui.Assistant(c, ui.AssistantOpts{
      Action: "/api/assistant",
      Page:   "/panel/assistant",           // the same conversation, as a page
      Hint:   "Asking about invoice " + id, // what it knows right now
      Chat:   ui.ChatOpts{Context: map[string]string{"invoice": id}},
  })
  ```

  The launcher is a link before it is a button: **without JavaScript it goes to `Page`**, which is
  the same conversation as a whole page. With JavaScript the kit's script opens a native
  `<dialog>` instead — focus trap and Escape from the browser, not from two hundred lines of ours
  — and `aria-expanded` follows the panel. It is composition and not a second chat: the panel
  holds a `ui.Chat`, so the streaming, the Markdown and the errors are the ones that exist.

- **`ui.ChatOpts.Context` and `ai.ServeOpts.Context`: what the page knows and the model does
  not.** `Context: map[string]string{"invoice": id}` becomes hidden `ctx.*` fields inside the
  chat's form. The script sends them in the JSON body; a browser with no script sends them as
  what they are, form fields. `ai.ServeOpts.Context` reads both and returns the messages that go
  in front of the history — what a field means is the app's decision, and a framework that
  guessed it would be wrong in every second application.

### Changed

- The `ui.css` budget went to 36 KB. `ui.Assistant` is three rules and about 250 bytes — the
  corner, the panel that scrolls, the log inside it — and there were 47 bytes left. The reasoning,
  including what was tried first, is in the test that holds the ceiling.

## 0.73.0 — 2026-09-10

Spec 092. Closes [#141](https://github.com/emersonjoe/trilha/issues/141).

### Added

- **`trilha client` reads a multipart body as the form it is.** It used to read one binary
  property and drop everything else: the synthetic document in this repository has always
  declared a `folder` beside the `upload`, and it never reached the caller. A generated client
  that quietly loses a field is worse than no client — nobody sees what is missing until the
  server refuses it.

  One binary field and nothing else keeps the signature it had — `file io.Reader, filename
  string`. Anything else becomes a typed struct:

  ```go
  _, err := c.Certificates().Upload(ctx, api.CertificatesUploadForm{
      File:  api.FilePart{Filename: "cert.pfx", Content: f},
      Senha: "…",
  })
  _, err = c.Documents().Batch(ctx, api.DocumentsBatchForm{Files: []api.FilePart{a, b, c}})
  ```

  A `[]FilePart` becomes several parts under one name, in the order of the slice — what a
  `list[UploadFile]` reads on the other side. Required scalars always travel; an optional one
  left at its zero value does not, the same rule the query already follows. The body is still an
  `io.Pipe`, so a file larger than the memory of the process crosses it, and a writer that fails
  closes the pipe with the error instead of hanging the request.

### Changed

- A generated method whose multipart body has more than one field now takes a form struct instead
  of `(file io.Reader, filename string)`. Regenerate with `trilha client` and the compiler names
  every call that has to change; a single-file operation is untouched.

## 0.72.0 — 2026-09-10

Spec 091. Closes [#140](https://github.com/emersonjoe/trilha/issues/140).

### Fixed

- **`trilha migrate next` no longer classifies every screen by the shell.** Measured on a real
  application: 20 of 20 screens came back **C**, almost all of them naming the same file — the
  chat the shell carries. The A → B → C order is the report's product, and a column that answers
  "C" for everything orders nothing.

  Two causes, and reaching a file was the common half of both. **A barrel is crossed by name**:
  `import { DataTable } from "@/components"` now follows the line of the `index.ts` that forwards
  `DataTable` and no other, because re-exporting is not using — before, one named import dragged
  in every sibling the index listed. **What a `layout.tsx` reaches is global**: it is the frame
  around every screen and the work of none of them, so it no longer decides a class, and it is
  listed once in a new **Global dependencies** section with the signals that make it work — what
  gets ported once, into the layout or into a single island inside it.

  What did not change is why the transitive read exists at all: a component that only one page
  imports still counts for that page, with its signal and its lines. A fifty-line `page.tsx` in
  front of a three-hundred-line component is still not a fifty-line port.

## 0.71.0 — 2026-09-10

Spec 090. Part of [#94](https://github.com/emersonjoe/trilha/issues/94), which stays open for the
half that measures the path to the API.

### Added

- **`bench/agent` gained a fifth scenario, `port-listing`.** Phase 7 shipped `ListParams`,
  `ui.DataTable`, `ui.Poll` and the fragment, and the ruler still ran the four scenarios from
  before — none of which touch any of them. A ruler that does not measure the thing you changed
  is a ruler that agrees with any result.

  The scenario hands the agent the `.tsx` the screen used to be, in Next.js, with the matching
  line of a `MIGRATION.md` beside it, and asks for the Trilha equivalent. The hidden test checks
  the port and not the typing: the columns are there, `?sort=tamanho&dir=desc` orders for real and
  says so with `aria-sort`, the page links keep the `?q=` (the classic loss when a
  `useSearchParams` is ported), the refresh is a fragment that answers the piece and not the whole
  page inside itself, and nothing of the project's own JavaScript came along for the ride.

  `Prepare` replaces `examples/blog`'s own documents screen with a stub, which is what makes the
  scenario honest in both directions: the agent has to write the screen, and the screen that was
  replaced is the proof the bar is reachable. `TestPortListingEhAtingivel` runs the hidden test
  against the untouched example — without it, a scenario can measure a bar nobody clears, and a
  bar like that cannot tell a bad agent from an impossible test.

## 0.70.0 — 2026-09-09

Spec 089. Part of [#117](https://github.com/emersonjoe/trilha/issues/117), which stays open for
the screens that still need recipes of their own.

### Added

- **The `app` template is administrable, and made of the recipes.** The issue says it plainly —
  *"the template becomes the result of `trilha add` over the current skeleton"* — and 0.69.0 made
  that possible. `trilha new --template app` now asks for `audit`, `api-keys` and `settings` and
  puts them under `app/admin/`, guarded by the `admin` role.

  They are **the recipes and not a second copy**: one source, so the template cannot age apart
  from what `trilha add` writes. Somebody signed in without the role gets 403 and not a redirect
  to the login — they are known, just not permitted, and sending them back to a login they
  already passed is a loop with no exit.

- **`trilha new --with <recipes>`** applies recipes at creation, on any template. `--with ""` is
  a choice and not an absence: typing it asks for the skeleton and gets it, and `--with audit`
  works on the blog template too.

- **`recipes.Options.At`** — where a recipe's screens land. It moves the screens and nothing
  else: what a recipe writes under `internal/` is not a screen and has no business moving with
  one. The addresses move with them, which is the part that would have gone wrong quietly: a
  recipe writing `/chaves` while the template puts it under `/admin/` is a form posting to a 404,
  and nobody finds out until they press the button.

## 0.69.0 — 2026-09-09

Spec 088. Part of [#116](https://github.com/emersonjoe/trilha/issues/116), which stays open for
the recipes it also lists.

### Added

- **`trilha add <recipe>` — the pattern, written into the project.** Half of what a management
  app needs is a pattern and not a primitive: the trail of who did what, the screen that issues
  API keys, the settings section somebody edits instead of redeploying. In the framework they
  would be rigid; as documentation they are work to copy. Now they are files the project receives
  and owns.

  Three to start: `audit`, `api-keys` and `settings`. `trilha add` with no name lists them one
  line each, and `--list --json` answers the same for the MCP server and an editor's agent.

  The difference from `generate` is the direction: `generate crud` writes from **your** code — a
  struct becomes a screen — and `add` writes from a recipe of the framework's.

  **Running it twice adds; it does not start over.** A file already there is skipped with a note,
  because by the second run it belongs to whoever received it. The one file a recipe edits is
  `app/setup.go`, and the insertion carries a `// trilha:add <recipe>` marker — that marker is
  what makes the second run recognise its own line instead of adding a second copy of a store
  nobody wanted twice. Three recipes leave one import block, not three one-line groups.
  `--dry-run` prints all of it and writes nothing.

  **CI applies every recipe to a fresh project and runs `trilha check`** — compile, vet, test,
  audit — with nobody editing anything. A recipe that broke quietly is worse than no recipe,
  because whoever ran it already has its code inside their project, so the test does not read the
  templates: it uses them.

  There is no "requires" gate, and that is deliberate: none of these three needs one, and a field
  with no consumer is a promise nobody asked for. It arrives with the first recipe that genuinely
  depends on something.

## 0.68.0 — 2026-09-09

Spec 087. Part of [#115](https://github.com/emersonjoe/trilha/issues/115), which stays open for
the flags it also asks for.

### Added

- **`trilha generate crud <Type>` — from a struct to the screens.** Between
  `trilha new --template app`, which brings one finished CRUD as an example, and
  `trilha generate page`, which writes an empty page, sits the task people repeat most: *I have a
  struct, I want the screen*. Ten times in one project, each with the same skeleton and a
  different small mistake.

  It writes five files and touches one: the store (interface plus memory, in the type's own
  package), the listing with search, sorting, pagination and a delete button that confirms, the
  create form, the edit form, a test that walks all of it, and the line in `app/setup.go` that
  puts the store where the pages look.

  `ID` is the key, and a struct without one is refused with that sentence — the generator does
  not pick a field, because the wrong key does not show up until the first `Update`. Timestamps
  and `json:"-"` stay out of the form and get stamped by the store, with "created" surviving an
  update. `validate` tags become the control's rules and the message beside the field.

  **Nothing is overwritten and there is no `--force`**: a generator that overwrites is a
  generator nobody runs twice, and a CRUD is exactly what you generate after having edited one.
  The one exception is `app/setup.go`, edited rather than refused because without that line the
  CRUD compiles and answers 500 on the first request — the worst outcome a generator can have,
  since it looks like it worked. The command names the file it touched.

  Everything is formatted before it is written, so `trilha check` is green with nobody editing
  anything — and a template that produced broken Go fails at generation, naming the file, instead
  of at the first compile with a line number into generated code. There is an end-to-end test
  that generates into a fresh project and runs `check`, generated test included.

## 0.67.0 — 2026-09-09

Spec 086. Part of [#118](https://github.com/emersonjoe/trilha/issues/118), which stays open for
the rest.

### Changed — incompatible

- **`Redirect` refuses an address that leaves the site**, and `RedirectExternal` is how you leave
  on purpose. Confirmed before writing any code: `c.Redirect("https://evil.example/x")` answered
  303 to the attacker. The destination of a redirect almost always came from a form or a query
  string — `?next=` is how somebody gets back to the page that asked them to log in — so a
  redirect that follows it anywhere is an open redirect: a phishing link on your own domain, with
  your own certificate.

  Sanitising instead of refusing is how an open redirect gets written with more steps.
  `//evil.com`, `/\evil.com` and `https:/\evil.com` all exist because each walked past a check
  somebody thought was enough. What passes is a path.

  **The repair is one word.** Where the destination is your own literal — a payment provider, an
  identity provider — it is `RedirectExternal`, and the separate name is the record that somebody
  meant it. Where the destination came from the request, the error is the bug being found. Inside
  this repository it moved two lines, both in `auth`: the redirect to the provider, and the
  provider's `end_session_endpoint`.

### Added

- **`trilha.Hint`** — an error carrying a code, the sentence that says what to do instead, and a
  documentation link. In `Env: Dev` the error page shows all three; in production it shows what
  it showed before, because the repair is for whoever writes the code and the person on the other
  side did not write it. It wraps, so `errors.Is` and `errors.As` reach straight through.

- **A production app refuses to start with a short signing key** (`E_SECRET_SHORT`).
  `ListenAndServe` answers the length it found and the command that makes a good one. Three
  deliberate limits: in dev it is one log line; it is `ListenAndServe` and not `New`, because
  `New` is what a test calls; and **no secret at all is left alone**, because that already fails
  loudly where signing is attempted and stopping an app that signs nothing would be the framework
  getting in the way of somebody who owes it nothing.

- **`trilha secret`** prints one — thirty-two bytes from `crypto/rand`, base64. "Generate a
  secret" without saying how is half an instruction.

- **`trilha audit`: a proxy with no `Timeout`.** The default is 30 s, and thirty seconds per
  pending request is what takes the whole app down when the API on the other side gets slow — and
  the failure arrives as "our app is down", which sends everybody looking in the wrong place.

Two rows of the issue's table turned out to be done already, and are worth recording as such: a
`ui.Live` channel on an unguarded route is a warning the audit has had since 0.36.0, and
`blob.Files.Serve` of a missing key has answered 404 rather than 500 since the module shipped.

## 0.66.0 — 2026-09-09

Spec 085.

### Added

- **`trilha ctx`: what a route demands, and the enums that exist** ([#124](https://github.com/emersonjoe/trilha/issues/124)).
  Two specs in a row left the same thing out for the same reason — the map reads source, and both
  of these live in a package-level declaration tied to where it is used. Finding that link is one
  job, so this is one spec.

  A route now says `needs docs:ver`, inherited the way the middleware chain is: the deepest folder
  wins, and a `MiddlewarePOST` shows on that method alone. It resolves the two shapes the
  documentation teaches — the guard called inline, and the package-level var `Middleware` returns
  — plus a wrapper of your own handing two strings to `RequirePolicy`, which is the idiom
  `examples/local-login` uses. Refusing that last one would have shipped a reading that does not
  work on this repository's own example.

  An `## Enums` section lists the domain lists `RegisterEnum` registered, joined to the
  declaration they came from, with values, labels and tones. It is there because somebody who does
  not know a list exists invents a second one, and then two screens spell "in review" two ways.

  Neither section exists for a project that uses neither: no lines, no JSON fields, no tokens.
  And what the reading cannot resolve does not appear — a module that comes from a variable would
  take a compiler, and a map that guesses is worse than a map that is quiet about one folder.

- **`trilha.LookupEnum` and `trilha.RegisteredEnums`**, exported now that they have a consumer,
  which was the condition written into the source in 0.46.0. `RegisteredEnums` answers a copy: a
  caller ranging over the real map while a `Setup` was still running would be reading a map
  somebody else is writing.

## 0.65.1 — 2026-09-09

### Fixed

- **`webhook`: the same delivery could go out twice.** The id reaches the queue from two places —
  `Emit` puts it there, and the clock puts it there again the moment the row comes due — and
  nothing stopped two workers from holding it at once. The row could not say: it stays `pending`
  for the whole attempt, which is exactly what makes a crashed attempt retryable.

  A worker claims the delivery now, and the partner gets the event once. Without the claim the
  regression test sees the same event arrive four times.

  It was CI's race build that found it, by being slow enough for the window to open — the failure
  looked like a flaky timing test, and was one delivery escaping twice.

## 0.65.0 — 2026-09-09

Spec 083.

### Added

- **`trilha/webhook` — telling another application** ([#112](https://github.com/emersonjoe/trilha/issues/112)).
  What gets written for this is an `http.Post` inside the handler, and it has four problems that
  none of them show up on the day the code is written. The visitor waits for somebody else's
  server. There is no signature, so the receiver cannot tell your call from whoever found the
  URL. There is no retry, so the partner restarting at three in the morning means that event
  simply never existed. And there is no record, so "did you send it?" is a grep.

  `Emit` records one delivery per subscription and returns; the delivery goes out on a worker,
  signed with HMAC-SHA256 of `timestamp.body` — the timestamp **inside** the signed string, so a
  captured request cannot be replayed a year later. 2xx in ten seconds is delivered; anything
  else waits and tries again on 1 min, 5, 30, 2 h, 12 h and then gives up, **keeping the last
  status and the first kilobyte of the body**, which is what turns "it failed" into "422, field
  destinatario required".

  There is a fifth problem, and it is the ugliest: the URL belongs to the partner but the person
  typing it works for you, and a webhook pointed at `http://169.254.169.254/` is your own server
  fetching the machine's cloud credentials and posting them to whoever registered the address.
  Every URL is checked when it is registered **and again at delivery** — a name that resolved to
  the partner then and to link-local now is the attack, not the accident — every address it
  resolves to has to be public, and the client follows no redirects. In dev, loopback and private
  addresses pass, because a receiver on `localhost:4000` is how anybody tries this first and a
  check that refuses it is one somebody turns off wholesale; link-local is refused everywhere.

  `Verify` is the other side, for a receiver written in Go: it reads the body, checks the
  signature and the age in both directions, compares in constant time, and hands the bytes back.
  `ui.WebhooksPanel` is register, list, retry and test, with the secret shown once — a
  `trilha.Secret` in the column, and a cookie of its own to cross the redirect.

  It is one sender in one process, and the package doc says so: two replicas send everything
  twice. There is no `webhook.SQL(db)`, the same choice every store here makes, and the recipe
  carries the whole implementation.

  `examples/blog` wires it to the task module — when a document finishes processing, the partner
  is told — with an integration test where the receiving end verifies the real signature.

## 0.64.1 — 2026-09-09

### Fixed

- **A data race in the blog example's task test**, found by CI's race detector on 0.64.0. The
  pace of the stages was a package variable a test wrote while another test's worker was reading
  it. It is a field of the engine now, read once from the environment when the app is built, so
  nothing is shared after that — and the tests shut their engine down, instead of leaving workers
  running into the next test.

- **The agent benchmark's ruler could not see the failure it measures.** `Verify` trims the
  output of a failing run to its last 4 KB, and the line it is checked against — `--- FAIL:` —
  falls outside that window when one failure is long enough to fill it. A hidden test that
  asserts on a page gets the whole rendered page in its message, which is two kilobytes of HTML,
  and the blog example growing a screen was enough to tip it over. Losing that line is not
  cosmetic: it is what separates "the hidden test ran and failed", which is the measurement, from
  "the fixture does not build", which is a broken ruler. The trim keeps the `--- FAIL:` lines
  now, and there is a test for it.

## 0.64.0 — 2026-09-09

Spec 082.

### Added

- **`trilha/task` — the work that outlives the request** ([#111](https://github.com/emersonjoe/trilha/issues/111)).
  Six screens of a real application start something long and then ask "is it done yet?". What
  gets written for that is one line — `go func() { processa(docID) }()` — and it has four defects
  that all show up in production. The error goes nowhere. The request's context dies when the
  browser closes, so half the work stops halfway. A panic takes down the whole process, web
  server included, because a background goroutine has nobody to recover it. And the screen has
  nothing to show, because there is no state: there is a goroutine.

  `Handle` registers the work by name and `Run` starts it. They are separate because of `Retry`:
  a closure lives as long as the process, and the task somebody wants to retry is usually exactly
  the one that died in a deploy. **Two runs with the same name and key, while one is alive, are
  one run** — the double click on the button does not process the document twice — and the key
  reaches the function as `Progress.Key`.

  `Setup` marks everything the store still calls queued or running as **interrupted**: those
  belong to a process that no longer exists, and a task stuck on "running" forever is the classic
  bug. `Shutdown` hangs on the app, so a deploy mid-run waits instead of cutting, and cancels the
  context when it runs out of patience.

  `ui.TaskProgress` is a `ui.Poll` that stops itself the moment the task ends, and draws an
  indeterminate bar when there is no step count — a bar stuck at 0% reads as broken.
  `ui.TaskTable` is the administration screen, with the retry button only on what has finished.

  **It is not a queue, and the package doc says so first**: tasks live in one process, two
  replicas run everything twice, and nothing survives a crash but the record. `Store` is the seam
  for anything more. There is no `task.SQL(db)` for the reason no store in this framework ships
  one — it would have to pick a placeholder dialect and own a DDL — and the recipe carries the
  whole implementation instead.

  `examples/blog` gained the four-stage processing of a document, the progress screen and the
  administration table, with a test that asserts the POST came back before the work finished.

## 0.63.0 — 2026-09-09

Spec 081.

### Added

- **`trilha/mail` — the messages an app actually sends** ([#113](https://github.com/emersonjoe/trilha/issues/113)).
  Every internal application mails somebody: the invitation, the link, the notice that a flow
  finished. The framework said nothing about it, so what got written was `net/smtp` inside the
  handler — and the questions that stops on are never about the product. 587 or 465. STARTTLS or
  implicit TLS. PLAIN or LOGIN. How to write a body without going back to 2003 tables. How to
  test without mailing a real person.

  The worst one is invisible: **`smtp.SendMail` has no deadline**, so a slow server pins the
  handler until TCP gives up, which the visitor sees as a page that spins. Here the deadline is
  the context's, on the connection, and a handler that gave up hangs up.

  **The body is an `h.Node`** — the same nodes the pages are written with — and every message
  goes out `multipart/alternative` with **the plain text generated from that same node**, so a
  client with no HTML reads it whole and a link becomes `text <https://…>` instead of
  disappearing. `mail.Layout` is the transactional email nobody should write twice: a centred
  table, widths in pixels, every rule inline, because Outlook renders with Word and Gmail strips
  `<style>` out of the head.

  Authentication never happens over a clear channel unless somebody types
  `SMTP.AllowInsecureAuth`: a server offering `PLAIN` unencrypted is misconfigured, not an
  invitation. `Bcc` is a recipient of the envelope and of no header. The headers the package
  writes cannot be replaced through `Message.Headers`.

  With `TRILHA_MAIL_URL` unset, **dev writes `.eml` files into `./mail`** — the format a client
  opens by double-clicking — and **production answers `mail.ErrNotConfigured`**. That asymmetry
  is the point: an app that quietly files invitations into a directory is an app whose users are
  never invited, and nobody finds out for a week. `trilha audit` warns about exactly that.

  `mail.Outbox` is how an application tests it: in memory, already taken apart into text and
  HTML, no network and no container. It lives in the package and not in a `_test.go` because a
  non-test package cannot import `testing` — everything that imports it registers the test flags
  in every binary of the project.

  The SMTP client is exercised against a real server on a real socket with real TLS, because
  that is the only way to prove STARTTLS was negotiated and that the password never left before
  it. `examples/local-login` gained the whole invitation flow: `c.Link` for the capability, the
  e-mail to deliver it, and an accept page in a folder of its own — a middleware guards its
  folder and everything under it, so an accept page under the invite screen would have demanded
  the session the invited person does not have yet.

## 0.62.0 — 2026-09-09

Spec 080.

### Fixed

- **`auth`: Keycloak roles never arrived** — roles are now read from the access token too.
  A login against a stock Keycloak worked and left `User.Roles` empty, so every `RequireRole`
  answered 403: **Keycloak puts `realm_access` and `resource_access` in the access token, not
  in the `id_token`**, and the callback only read the `id_token`. The symptom looks like a
  permissions misconfiguration and is a claim read from the wrong token.

  `Callback` now completes the role claims from the access token when it is a JWT from the same
  issuer. Identity still comes from the `id_token`, always, and the `id_token` wins wherever
  both carry the same claim — only what is missing is filled in. An opaque access token, one
  that does not verify, or one from another issuer is not an error and grants nothing: the
  login was already proven.

### Added

- **Live test suites against real servers** — `blob/s3_live_test.go` (MinIO) and
  `auth/oidc_live_test.go` (Keycloak). The test servers written here recompute what this code
  does the way this code does it, which is internal consistency and nothing else; a real server
  is what tells you the protocol was understood. They are skipped unless `TRILHA_S3_TEST` /
  `TRILHA_OIDC_TEST` point at one, so `go test ./...` still needs no network and no Docker.

  The S3 one creates the bucket, puts, gets, stats, lists, **fetches the presigned URL with a
  client that signs nothing**, watches an expired URL be refused, and deletes. Run once with the
  wrong secret, MinIO answers `SignatureDoesNotMatch` — which is what says the passing run means
  something. The OIDC one provisions realm, client, user and role through the admin API and then
  logs in through a cookie-keeping browser, all the way to a guarded page.

  It was the second one that found the Keycloak bug above.

## 0.61.0 — 2026-09-09

Spec 079.

### Added

- **`trilha/blob` — where the file lives** ([#114](https://github.com/emersonjoe/trilha/issues/114)).
  The framework knew how to receive a file and how to hand one back; where to keep it was never
  said, and the example wrote into `./uploads` with the name the client sent — both classic
  mistakes on one line.

  **The key is the content, never the name**: SHA-256, two levels deep, with the extension of the
  sniffed type (`ab/cd/abcd…ef.pdf`). Path traversal is not prevented by a check, it is
  impossible — nothing from the request reaches the key. The same file uploaded twice is one
  object, and no directory ends up with a hundred thousand entries.

  Three stores: `Disk` (the default, with an atomic write, so a crash never leaves a key that
  exists and cannot be read), `Memory` (for tests, and its reader seeks, so a test that passes
  here does not fail on disk over `Range`), and `S3` — **the signature written here, about two
  hundred lines, no SDK**, which is what keeps this module optional instead of the framework
  growing a dependency tree. It puts, gets, heads, deletes, lists and presigns; more than that is
  a reason to use the SDK in your own code.

  `Serve` is `http.ServeContent` from disk — `Range`, `304`, `HEAD` — and a redirect from a store
  that can presign, with the bytes never touching the application. **A presigned URL is a
  capability**, and the docs say so: whoever holds it has the file until it expires, with no
  session and no log of yours; `ServeOpts{Proxy: true}` is the answer when that is not acceptable.

  `Orphans` is the sweep every application ends up needing — a row deleted while the object
  stayed, an upload that failed after the write.

  Deduplication is the module's; deciding what it means is not. `Ref.SHA256` is there to count
  references with; `Delete` removes the object, and whether that is right when two rows point at
  one key is a business rule, not something a storage package should answer for you.

  `TRILHA_BLOB_URL` picks the store, and a URL it cannot read is a **panic at boot** rather than a
  quiet fallback: an application that starts with the wrong storage loses files quietly.

### Verified, and not

The SigV4 signature is checked against a test server that **recomputes** it with the secret: a
badly signed request fails there for the same reason it would fail at AWS. It is **not** checked
against an official AWS test vector — there was no way to verify one offline, and a made-up
"known vector" would suggest a guarantee that does not exist. The failure mode is loud: a wrong
signature is a 403 on the first call, not a quiet leak. A run against a real MinIO is one
`docker run` away and worth doing once.

### Not here

`Orphans` takes a function and not an `iter.Seq` (Go 1.22; the shape already matches, so the
signature changes without breaking anyone when the minimum moves), and the SVG-with-script check
stays in `Ctx.File`/`Ctx.Inline` where it already is — `Put` receives what `Ctx.File` approved,
and a second copy of that list is the copy that falls behind.

## 0.60.0 — 2026-09-09

Spec 078.

### Added

- **Multi-tenant by column** ([#110](https://github.com/emersonjoe/trilha/issues/110)). One column
  is the most common shape of multi-tenant, and forgetting that column in one query is the most
  common bug of multi-tenant: the report that shows another organisation's rows, found by a
  customer. Trilha has no ORM and should not have one — but the tenant is session data, and the
  session is the framework's.

  `auth.User.Tenant` is a field of its own, next to `Roles`, because everything the framework does
  with it has to find it in the same place in every application: it goes into the audit trail as
  `actor.tenant` and onto the access record as `tenant`. `auth.Tenant(c)` reads it in one call, so
  the `WHERE` still reads like a `WHERE`. `RequireTenant` refuses a session with no organisation —
  redirecting a browser to `Options.ChooseTenantPath`, answering 403 to anything else, because a
  redirect to a screen is not an answer an API can use — and `SwitchTenant` moves the session and
  audits both sides.

  **The framework carries the value and points at the query that forgot it. The query is yours.**
  A `WHERE` generated by this package would be a `WHERE` nobody could read in a review.

- **`trilha audit` counts the tenant filter.** Per table, how many queries filter by tenant, and
  which ones do not — with the file and the line:

  ```
  warn  queries that may be missing the tenant filter
        internal/docs/repo.go:88: documents is filtered by tenant in 7 of 8 queries, and not in this one
  ```

  It is a text heuristic and says so in its own message: no SQL parser, no verdict, a place to
  look. Two filtered queries are the threshold (one is not a pattern), and `_test.go` does not
  count — a fixture full of queries would make the tool accuse what does not exist in production.

### Changed

- The tenant goes on the **access record that already existed**. The first version of this wrote a
  second `request.tenant` line, which would have traded one problem for another: whoever
  investigates would have had to join two lines.

### Not here

`--tenant` in `generate crud` and in the app template ([#115](https://github.com/emersonjoe/trilha/issues/115),
[#117](https://github.com/emersonjoe/trilha/issues/117)), and multi-tenant by schema or by
database — another shape with other decisions, and mixing the two into one API would make both
worse.

## 0.59.0 — 2026-09-09

Spec 077.

### Added

- **`c.Link` and `c.Claim` — the link that works with no login**
  ([#106](https://github.com/emersonjoe/trilha/issues/106)). Three flows in every internal
  application happen without a session: somebody outside fills in a form, somebody checks a
  document by a code, somebody answers a request from an e-mail. The framework had the primitive
  — the signer — and not the pattern, and what gets written without it is a random string in a
  table, in the clear, with no deadline.

  **With `Uses: 0` there is no state at all**: no row, no lookup, no cleanup — verifying is a
  signature check. That is the verification code printed on a document, and it is what makes the
  common flow need no table.

  **Reading is not spending.** `Claim` checks that a use is left; only `Consume` takes one, and
  after the work. Otherwise a reload would burn the link somebody is still filling in, and a
  validation error would cost them the invitation.

  **All four failures answer the same 404** — wrong signature, wrong purpose, expired, spent.
  Telling a stranger which one happened tells them how close they are. A wrong token also costs
  the address a point of a small budget, because guessing a token in a URL is brute force.

  The purpose is part of the token: a link to a form does not open a verification, even signed by
  the same application with the same key. And what travels inside is **signed, not secret** —
  said in the doc comment, the reference and the recipe, with a test so nobody discovers it the
  other way.

### Not here

`E_CLAIM_BEHIND_LOGIN` in `gen`: reading a route's middleware statically is the same debt as
[#124](https://github.com/emersonjoe/trilha/issues/124) and goes in with it. The attempt budget
is also **a refilling one and not an hour of blocking**, which is a deliberate difference from
the issue: blocking by address turns one clumsy person behind an office NAT into an outage for
everybody behind it, and guessing is just as infeasible either way.

### Changed

- A negative `TTL` used to become one hour, silently. A caller computing "until the end of the
  day" after midnight would have got a valid link out of a bug; it is now an error. Zero is still
  the one-hour default.

## 0.58.0 — 2026-09-08

Spec 076.

### Added

- **`auth.APIKeys` — the key this application issues**
  ([#105](https://github.com/emersonjoe/trilha/issues/105)). The framework had a session cookie
  and somebody else's bearer (OIDC). The third case was missing, and it is a pile of security
  rules a beginner does not know: store only the hash, show the secret once, keep a handle so a
  key can be found without opening the hash, a scope per route, a limit per key rather than per
  address, revocation that takes effect now, a record of use. The first version always stores the
  key in the clear.

  **Only the hash is stored**, peppered with the new `trilha.Pepper` — HMAC-SHA256 under a key
  derived from the app's secret, sister to `Seal` from 0.57.0. Without a secret, `Issue`
  **refuses**: an unkeyed hash would look like it worked and leave a table anybody can attack
  offline.

  The comparison is constant time, and revocation and expiry are checked **after** it: answering
  faster for a revoked key than for a wrong one tells whoever is guessing which of the two
  happened. All three are the same 401 with `WWW-Authenticate`.

  A key is an actor: `Require` puts an `auth.User` in the request with the scopes as roles and
  `via: "api_key"`, so `c.Audit`, the log and the policy work with no extra line. The limit is
  **per key**, use is recorded **once a minute**, and a scope the application never declared is a
  panic when the route is wired — the alternative is a route that guards nothing because of a
  typo.

  `ui.SecretOnce` is the card that shows the key once, with the sentence that has to be there;
  `ui.APIKeysTable` lists them by handle and never by key.

- **`trilha.Limiter`** — the token bucket `Config.RateLimit` already used, exported so a limit
  keyed by something other than an IP does not need a second implementation. **`trilha.Pepper`** —
  a keyed hash under the app's secret, for an API key and never for a password.

### Fixed

- **A bug that only showed up sometimes.** The secret was base64url, whose alphabet **includes
  `_`** — the separator in `ak_<handle>_<secret>`. The split broke in the wrong place whenever
  the random bytes happened to encode an underscore: three tests failing, two passing, a
  different set each run. The alphabet is now lower-case base32 — letters and digits and nothing
  else — and the split is `SplitN`.

- Two repeated attributes in the kit's own markup, which the example screen showed:
  `class="ui-input ui-input"` and two `type="button"` on one button.

### Not here

`trilha openapi` marking the key-guarded routes with `securitySchemes`: that is the generator
reading a route's middleware, which is the same static reading
[#124](https://github.com/emersonjoe/trilha/issues/124) records as scanner debt, and it goes in
with it.

## 0.57.0 — 2026-09-08

Spec 075.

### Added

- **`trilha.Seal`, `trilha.Open` and `trilha.Secret` — encrypt this to store it**
  ([#108](https://github.com/emersonjoe/trilha/issues/108)). The framework had a secret, a signer
  and signed cookies, and no way to encrypt a value at rest. What gets written instead is a token
  in the clear, then AES copied off the internet with a fixed IV, then the whole key coming back
  in a `GET` and showing up in the DevTools.

  AES-256-GCM, a random nonce per value, and a key derived from the app's secret with HKDF-SHA256
  under a fixed info string — **the key that encrypts is never the key that signs**. The first
  byte is the format version and travels as additional data, so changing it invalidates the tag
  instead of becoming another format. `Open` tries the current secret and then
  `Config.PreviousSecret`, which is what makes a rotation possible, and answers one error for
  both "not mine" and "cannot open": telling them apart tells whoever is guessing which of the
  two they got right.

  `trilha.Secret` is a string with every accidental exit closed: JSON, `String` and `slog` answer
  a mask, `Reveal()` is the only way to read it, and a form field that comes back **empty or
  masked leaves the stored value alone** — the "leave blank to keep" every settings screen writes
  by hand.

  **`Value()` is the driver method, not the reader.** The issue asked for it the other way round
  and it cannot be: a `Secret` is a string underneath, and `database/sql` converts a
  string-kinded value all by itself — so unless `Value()` is the `driver.Valuer`, passing a
  `Secret` to a query stores the plaintext, silently, which is the exact accident the type exists
  to prevent.

  `Schema` grew a `password` type, so a `Secret` inside a `trilha.Settings` section draws as a
  password field that is always empty, with the mask of what is stored in the help line.
  `ui.SecretField` is the same field for a hand-written form.

  `trilha audit` warns when there is a `trilha.Secret` in the project and no
  `TRILHA_PREVIOUS_SECRET`: rotating then is the moment every stored token stops opening.

### Not here

A key manager. The key comes from the app's secret, and the threat model now says so in both
languages: this is encryption against a database dump and a backup, **not** against the operator
or anybody holding the environment. Pretending otherwise would be worse than not encrypting.
Automatic re-sealing on rotation is also out — the application knows where its values are stored;
the framework has no database to sweep.

## 0.56.0 — 2026-09-08

Spec 074.

### Added

- **`trilha.Settings[T]` — the configuration an administrator changes without a deploy**
  ([#107](https://github.com/emersonjoe/trilha/issues/107)). Every application writes this by
  hand: a settings table, a GET that answers JSON, a PUT, a screen with one form per section —
  and validation in none of them. Here the struct is the configuration and the screen comes from
  it.

  The tags do three jobs and none of them is new: `json` stores, `form` names the input (the same
  name `Bind` already reads), `validate` is the rule. `label` and `help` are what a person reads.
  `ui.SettingsForm` draws one field per field, of the type the tags asked for, and
  `trilha.SchemaOf[T]()` is that reflection on its own — the form of any struct, from its own
  tags.

  **A 422 saves nothing**, which is the half every hand-written settings page gets wrong: it
  validates on the screen and saves anyway. **A section written by an older version of the struct
  does not bring the app down**: a renamed field keeps its default, and an unreadable value falls
  back to the defaults with a line in the log, because an empty configuration in production is
  worse than an outdated one. **The audit line names the fields that changed and never their
  values** — a settings page is where a token lives.

  `SettingsStore` is two methods over whatever the app already runs; nil keeps the section in
  memory and says so once.

### Not here

`trilha.Secret` and `ui.SecretField` (they are [#108](https://github.com/emersonjoe/trilha/issues/108),
still open — what would have leaked first, the audit copying values, is already closed);
`settings.SQL` (no DDL in a framework with no database dependency, same as `audit.SQL` in
0.49.0); and `[]string` with `oneof` as checkboxes — `Schema` has no multiple-choice type, and
inventing one here would be deciding for another issue in the corridor. That is why a slice is
the case that panics, with a message saying what a settings struct holds.

## 0.55.0 — 2026-09-08

Spec 073.

### Added

- **`ui.Tree` and `ui.TreePicker` — the hierarchy, and the field that picks one node of it**
  ([#101](https://github.com/emersonjoe/trilha/issues/101)). A tree with thousands of nodes is
  the component people go to npm for: expanding, searching and the keyboard are each easy and
  together are three hundred lines. The kit had `ui.Combobox` for a flat list and nothing for a
  hierarchy.

  **A node is `<details>`, and that is the whole no-JavaScript story.** The script draws nothing:
  it fetches the children the first time a branch opens, instead of asking for a whole page. A
  node whose children already came from the server asks for nothing — which is how the path down
  to the current node arrives open and complete on the first render, including after a 422
  brought the form back.

  **The picker posts a radio.** No hidden input to keep in sync, no text to resolve on the
  server: somebody with no script browses the same `<details>` and picks the same radio, and the
  form posts the same field.

  The roles are the real ones and the keyboard is the real one — arrows through what is visible,
  `Home`/`End`, `*` to expand everything — with only the first node in the tab order, because a
  tree is one stop and the arrows move inside it. `ui.tree.js` is optional, like `ui.nav.js`: a
  page with no tree does not download it.

### Fixed

- **`AddRule` panicked with "already registered" when `Setup` ran twice** — and its own doc
  comment says to register rules *in Setup*, which is exactly what a test suite does once per
  test. The same function registering again is now accepted (compared by pointer); two different
  functions under one name is still a panic, which is the bug the guard exists for. Same trip
  `RegisterEnum` took in spec 064, same way out.

- **Two `role` attributes on one element.** The picker's tree emitted `role="tree"` and
  `role="group"` together — not a stronger promise, an invalid one. A tree of radios is a field
  and announces itself as a group of choices; a tree of links is a navigation; the choice happens
  once. An empty `Label` no longer becomes `aria-label=""` either: naming a field with nothing is
  worse than not naming it, because it hides whatever the `<label>` around it would have said.

### Not here

Expanding everything without script (`*` is the keyboard, and the keyboard is script) and virtual
scrolling (it would be a second rendering path in JavaScript, which is the opposite of what this
component does).

## 0.54.0 — 2026-09-08

Spec 072.

### Added

- **`ui.AuditTable` — the screen that reads the trail**
  ([#128](https://github.com/emersonjoe/trilha/issues/128)). 0.49.0 gave the framework `c.Audit`
  and left this out with the reason written down: it depended on `c.CSV`, and without the export
  button it was a `DataTable` with five columns. `c.CSV` shipped in 0.50.0.

  It **is** a `DataTable` underneath, and that is the point: the filter form, the ordering links,
  the pagination and the fragment swap are the ones every other listing already has. A trail that
  behaved differently from the rest of the app would be a second thing to learn, with its own
  copy of four mechanisms that already exist.

  **Reading the trail is still the application's job.** `Config.Audit` is a write interface with
  one method and did not grow a `Read`: the framework has no database, and the query behind this
  screen — a period, an actor, a table this app chose — is not something it could write. The
  example's is thirty lines over a slice.

  `Fields` is a detail and not a column: each action carries its own keys, so a column per key is
  a table that grows a column every time somebody audits something new. The keys come out sorted,
  because a detail that shuffles between two loads of the same screen is a detail nobody trusts.

  The export button carries the query that is on screen — an export that ignores the filter in
  front of somebody is an export of the wrong thing, and they only find out in the spreadsheet.

### Fixed

- **The `local-login` example did not declare `Config.Locale`**, so a component carrying its own
  text spoke English inside an application written in Portuguese. Same finding as 0.50.0 in the
  blog example, in the other example.

### Not here

The period filter the issue asks for. A date range belongs to the application's query, and a
pair of fields here would only be worth it if the component also built that query — which is
exactly what it deliberately does not do. `q` and the action cover the common path; the example
shows where the rest goes.

## 0.53.0 — 2026-09-08

Spec 071.

### Added

- **`c.Draft` — where step one lives while somebody is on step two**
  ([#103](https://github.com/emersonjoe/trilha/issues/103)). A form in several screens asks one
  hard question, and it is not the HTML. What gets written instead is a page full of
  `<input type="hidden">` (which the first upload breaks), a half-filled row in the database
  (which every report then has to learn to ignore), or one enormous screen with everything on it.

  `c.Draft(name)` has three methods — `Load`, `Save(v, ttl)`, `Clear` — and keeps the draft in a
  **signed cookie** under 2 KB of JSON: nothing to configure, nothing to clean up, and it expires
  on its own. Above that it needs `Config.Drafts`, three methods over whatever the app already
  runs. **Without a store, `Save` returns an error naming that field** rather than setting a
  cookie the browser would drop without a word — a form that loses step one in silence is the
  worst outcome available here. (The limit is 2 KB and not the 3 KB the issue proposed: what goes
  in the cookie is base64 of the draft plus an expiry and a signature, and 3 KB of JSON crosses
  the browser's 4 KB.)

  `ErrNoDraft` is an answer, not a failure — never saved, finished, expired, tampered with, or
  another browser — and it is what sends somebody back to step one. A draft written by an older
  version of the struct answers the same way: the field was renamed between deploys, and starting
  over beats a 500 in the middle of somebody's form.

  A draft is signed, so it cannot be edited by hand, and it is **not secret**: what is in a cookie
  travels to the browser and can be read there.

- **`ui.Steps`** draws the indicator: steps already done are links, the current one carries
  `aria-current="step"`, and the ones ahead are plain text — a wizard where step three is one
  click away is a wizard whose steps did not have to happen in order.

- The **"A form in steps"** recipe, in both languages, and a three-screen wizard in
  `examples/cadastro`. The part of it worth copying is not the framework call: it is **one struct
  per step**, each with only its own rules.

### Not here

`Draft.Attach` and `Draft.Attachment`, which the issue asks for. They need what the framework
does not have — a temporary directory, a token, a janitor, and deleting the file when the draft
expires. The issue describes them as if that lifecycle already existed ("cleaned up along with
the temporary uploads"); it does not, and building a second private copy of it inside `Draft` is
the duplication that [#114](https://github.com/emersonjoe/trilha/issues/114) (`trilha/blob`)
exists to avoid. The recipe shows step one saving the file and keeping its path in the draft.

## 0.52.0 — 2026-09-08

Spec 070.

### Fixed

- **`Inline` could not be shown in place, which is the one thing it exists for**
  ([#102](https://github.com/emersonjoe/trilha/issues/102)). Every response goes out with
  `X-Frame-Options: DENY` and `frame-ancestors 'none'`, and a document carrying those cannot be
  framed by anything, including a page of the same app. `Inline` now relaxes that pair to
  same-origin **on that one response**. `Attachment` keeps `DENY`; an app that wrote its own
  `Security.CSP`, or marked `Security.Delegated`, is left exactly as it was.

  **The advice this repository gave for the blank iframe was wrong, in four places** — the
  `Inline` doc comment, the `Ctx` reference in both languages, and the "From Next.js" recipe.
  All of them said to add `frame-src 'self'` to `Security.CSPExtra` on the page doing the
  framing. The default policy already has `default-src 'self'`, which covers `frame-src`: the
  page was never the problem. Anybody who followed it changed a policy that was not blocking
  anything, kept the blank frame, and lost the trail. The browser had been saying so all along:
  *"Framing … violates the following Content Security Policy directive: frame-ancestors
  'none'"* — the framed answer's policy, not the page's.

### Added

- **`ui.Preview`** — the file beside its metadata, which is the screen every document
  application has. A bar with the title, download and "open in a new tab"; a frame for what a
  browser renders; an `<img>` for an image, where a click opens the full size (the zoom, with
  no script); and for a type `Inline` refuses — HTML, SVG, XML — a card saying it cannot be
  previewed, with the download button, instead of a blank frame that explains nothing.

  **The sandbox is chosen per type, and that was measured.** The browser's PDF viewer refuses to
  run inside a sandboxed frame: the request comes back blocked and the frame is blank with
  nothing in the console. The two flags that would bring it back — `allow-scripts` with
  `allow-same-origin` — are precisely the pair that lets a same-origin document take its own
  sandbox off, so the attribute would be a label and not a fence. A PDF is framed without one;
  text and images keep `allow-same-origin`, which was verified rendering.

- **`trilha.CanInline(ctype)`** answers, from outside, the question `Inline` answers inside: is
  this a type a browser shows rather than runs. The blog example had a hand-written second copy
  of that list, and the second copy is the one that falls behind.

- **`trilha audit` warns about a hand-written `<iframe>`**, with the advice pointing at the
  framed answer rather than at the page.

### Changed

- The Portuguese threat model was three rows shorter than the English one. The two missing rows
  about downloads are back, and both now carry the row about framing.

## 0.51.0 — 2026-09-08

Spec 069.

### Added

- **`ui.Defer` — serve the page now, fill the slow part a moment later**
  ([#98](https://github.com/emersonjoe/trilha/issues/98)). Server-side rendering makes the
  loading skeleton disappear, because the page arrives ready. It disappears for a reason the
  beginner meets again from the other side: a dashboard that needs seven queries to draw now
  waits for the slowest of the seven. `ui.Defer(c, id, src, opts)` renders a placeholder and
  asks for that fragment as soon as the page has loaded — once, with no clock, carrying the
  session and the headers of the page it sits in.

  It is `ui.Poll`'s machinery with the clock left out, which is why `Then: ui.Poll("30s", src)`
  loads now and watches from then on with no extra code: the attributes travel on the same
  element and the route's answer decides the rest.

  **A fragment that fails shows a message and a "try again" in the hole**, not a skeleton
  pulsing for ever — and that block is rendered on the server and hidden, so every sentence and
  every class stays on the Go side and the behaviour never has to know a language. **Without
  JavaScript the placeholder carries a `<noscript>` link** to the same route, which answers as a
  page: the slow part is one click away instead of missing.

  `Height` is not decoration: a placeholder shorter than what replaces it makes the page jump
  under the cursor of somebody who had already started reading.

### Fixed

- **The blog example's copy of the kit was stale.** `public/ui.css` had been sitting at the
  version from spec 064, without the enum tones. The `local-login` example guarded one file
  (`ui.live.js`); the blog guarded none, and the browser — not the suite — is what showed it:
  the attribute was in the HTML and the behaviour never came. The blog now checks every
  `public/ui*` against what the package embeds.

### Not here

`E_NESTED_DEFER` in `gen`, which the issue asks for. Nesting is dynamic — route A defers to B,
and B's own page has a defer of its own — so a scanner that cannot see across routes would only
catch the case nobody writes. What is here instead is the guarantee that matters: a set of ids
already asked for, so a fragment that answers with a defer of its own id cannot ask for ever.

## 0.50.0 — 2026-09-08

Spec 068.

### Added

- **`c.CSV` and `trilha.BindCSV` — the spreadsheet, both ways**
  ([#109](https://github.com/emersonjoe/trilha/issues/109)). Every internal application does
  this twice: a button that downloads the list, and a screen that takes it back. Both fail in
  the same few places, and none of them is interesting — which is exactly why nobody gets them
  right. On the way out: no BOM, so Excel opens every accent as mojibake; a comma where that
  person's Excel expects a semicolon, so the file opens as one long column. On the way in:
  "error in the file", which leaves somebody to find one bad date among four thousand rows by
  eye.

  `c.CSV(name, rows)` takes a slice or a receive-only channel — the channel is what a
  two-hundred-thousand-row export wants, written as it is produced with the write deadline
  lifted. `Config.Locale` decides the separator, the date format, the decimal mark and the word
  for a boolean. **The BOM is the one thing with no option**: there is no application for which
  mangled accents are the desired behaviour.

  `trilha.BindCSV(r, &rows)` detects the separator and the BOM, matches the header by tag in
  any order, and **validates each row with the same `validate` tags a form uses** — a rule
  written once holds on the screen and in the import, translation included. `res.Errors` is
  `{Line, Column, Message}`, with the line taken from the reader rather than from a counter of
  our own: one cell containing a newline would otherwise shift every message after it by one.

  A required column missing from the header is one message at line 1, not the same message on
  ten thousand rows. A heading no field claims is a warning, because a spreadsheet grows a
  column all the time and refusing the file for it only teaches people to delete columns before
  uploading. Only rows that pass are appended, and `MaxRows` (100,000) is an error rather than
  a truncation — half an import that reports success is worse than one that fails.

- **`ui.CSVErrors`** renders the rejected cells as a table of line, column and problem, twenty
  at a time, with the warnings under them.

- **`Upload` is an `io.Reader`.** One line, and it is what lets `BindCSV(up, &rows)` be the
  call without the caller reaching into the struct for `.File`.

### Changed

- **The blog example declares `Locale: "pt-BR"` and `TimeZone: "America/Sao_Paulo"`.** It is an
  application written for people who read Portuguese, and until now it said so everywhere
  except in the one place that decides what a spreadsheet, a date and a number look like.

### Not here

`iter.Seq` for the export, which the issue asks for: this module builds on Go 1.22, where it
does not exist, and the channel covers what that part of the issue actually wanted. The
issue's `c.Draft` comes from [#103](https://github.com/emersonjoe/trilha/issues/103), which
does not exist yet; the recipe shows the flow without it.

## 0.49.0 — 2026-09-08

Spec 067.

### Added

- **`c.Audit` — who did what, in one line**
  ([#104](https://github.com/emersonjoe/trilha/issues/104)). Every internal application ends up
  needing the trail, and the framework already held half of it: the request id, the client IP
  behind `TrustedProxies`, the session, the route pattern. What was missing was the sentence
  and a place for it. What the beginner does instead is `slog.Info("deleted", "id", id)`, which
  loses the actor, the address and the request id — or a table that half the handlers forget to
  write to. Both failures are the same one: the information was right there and nobody joined
  it up.

  `Config.Audit` is an interface with one method, because the decision an application actually
  makes is *which table*, not *which shape*. Leave it nil and the record goes to the logger
  with `kind=audit`, which is enough to grep and enough to ship a first version with.

  **A sink that fails does not take the response with it.** The error is logged, loudly, and
  the request carries on: the document was deleted either way, and refusing to answer now would
  lose the trail *and* confuse the person who did it — two failures instead of one.

  `auth` fills in the actor, so any route behind `Require`, `RequireRole` or `RequirePolicy` is
  attributed without the application writing a line; an application that authenticates its own
  way calls `c.SetActor` once. Nobody recognised is recorded as `anonymous` and **is recorded**:
  a trail that silently drops the anonymous action has a hole exactly where somebody would
  look. `trilha audit` warns when `c.Audit` is called in a project where no route requires a
  session.

  `Route` is the pattern and not the path — the concrete id is already in `Target`, and the
  pattern is what lets a query group a thousand deletions into one row.

### Changed

- **`auth` sets the session and the actor in one place.** There were five `c.Set(ctxKey, u)`
  scattered through the package; five places doing two things is where the fifth forgets one of
  them.

### Not here

`audit.SQL` and `ui.AuditTable`, both asked for by the issue. The first would put DDL for two
SQL dialects into a framework that has no database dependency at all — a bigger decision than
this change, and the one-method interface exists precisely so the application writes its own
`INSERT`, as the example does. The second depends on `c.CSV`
([#109](https://github.com/emersonjoe/trilha/issues/109)), which does not exist yet; without
that button it is a `DataTable` with five columns.

## 0.48.0 — 2026-09-08

Spec 066.

### Added

- **`ui.Date`, `ui.Bytes`, `ui.Duration`, `ui.Number`, with `Config.Locale` and
  `Config.TimeZone`** ([#99](https://github.com/emersonjoe/trilha/issues/99)). The framework
  says, rightly, that it has no locale and that money belongs to the application. But a date, a
  size, a duration and a count are not domain: they are the same everywhere, and every
  application writes them again — fifteen screens with a hand-rolled date formatter in the
  measured app, all of them with the same beginner's bug, which is no time zone, no
  `<time datetime>`, and no answer for null.

  A missing value renders `—` and never `01/01/0001`. The text is local and translated while
  the `datetime` attribute is always the instant in RFC 3339 UTC, so a sort, a copy-paste or a
  screen reader gets the fact and not the presentation. `Bytes` is base 10, which is what the
  reader's own file manager shows them, with the exact count in the title.

  `Relative()` writes "3min ago" and does not move: the kit has no clock and does not want one
  — a screen that needs the number to keep changing puts the piece in a `ui.Poll`, which is a
  decision the page makes and pays for once.

  An unknown `TimeZone` falls back to UTC **and says so in the log**. Falling back in silence
  would shift every timestamp on the screen with nothing looking broken. The zone is resolved
  once and remembered, failure included: loading one reads the filesystem, and a page with
  fifty dates would otherwise read it fifty times.

  Money stays out. The currency, where the symbol goes and how a negative reads are the
  application's to decide, and a framework that guessed would be wrong in somebody's country.

- **`trilha audit` warns about a `time.Format("02/01/2006")` inside `app/`** — a layout in the
  page ignores `Config.TimeZone`, which is how a date shown to somebody in another country ends
  up simply wrong.

### Note on the signature

The issue proposed `ui.Date(t)`; these take a `*Ctx`. A package-level language would be shared
by two applications in one process — which `trilha.Provide` and the embedded app exist to
support — and the second one to boot would silently change the first. Spec 046 moved the
reference app off package state for that exact reason.

## 0.47.0 — 2026-09-08

Spec 065.

### Added

- **`ui.Empty` and `ui.EmptyError` — the empty state, and the one that failed**
  ([#97](https://github.com/emersonjoe/trilha/issues/97)). Thirty-five screens of the measured
  application have an empty state written by hand and no two are alike; whoever starts writes
  a `<p>` and leaves it there, and a `<p>` says the screen is empty without saying what to do
  about it. `Hint` is the field that earns its place — "Send the first PDF and classification
  starts on its own" is the difference between a dead end and a next step.

  An icon the kit does not carry draws nothing instead of panicking: `ui.Icon` panics on an
  unknown name, which is right for a page somebody is writing and wrong for a component that
  draws whatever an option happens to hold — and the screen that is already empty is the worst
  place for a 500.

  `ui.EmptyError(c, title, err, action)` shows the real error **only in development**. A
  driver's sentence on a production page is an information leak with a friendly font.

### Changed

- **`ui.DataTable` tells an empty list from a list filtered down to empty.** Saying "nothing
  here" to somebody who just searched for *xyz* tells them the application is empty, when what
  happened is that their term matched nothing — nine screens of the measured app get this
  wrong. With no search it draws "Nothing here yet"; with `?q=xyz` it names the term and
  offers a link that clears it **and goes back to the first page**, because clearing the
  search while keeping `page=2` only leads to another empty screen. `ListState.Empty` still
  replaces both, which is what an application that does not speak English wants.

## 0.46.0 — 2026-09-08

Spec 064.

### Added

- **`trilha.Enum` — a domain list declared once**
  ([#96](https://github.com/emersonjoe/trilha/issues/96)). A status, a document type, a
  pipeline stage: written by hand it lives in four places — the badge on the table, the
  options of a select, the validation of the form and a comment on the tag — and the fourth
  one is where the label is wrong. `examples/cadastro` had exactly that before this: two
  radios with the values typed in, a badge that printed the raw value, so somebody who chose
  *Mensal* saw `mensal` in the list.

  One declaration now answers all four. `Tone` is one of six names from the theme and never a
  CSS class — whoever declares a status picks a meaning, and picking a colour is how two
  screens end up with two different greens.

- **`ui.Status(enum, value)`** — the badge: the label, in the tone the enum declared. A value
  the list does not know renders raw and muted, because a row written before somebody retired
  that value must not take the screen down.

- **`enum=<name>` in the validate tag**, with `trilha.RegisterEnum` naming the list in `Setup`.
  The message lists the labels and not the values: the person filling the form read labels.
  Registering the same list again is fine — `Setup` is where this belongs and a test suite
  boots the app once per test — while two *different* lists behind one name panic, because the
  form would validate against one and the select would draw the other.

### Note

The issue also asked for `trilha ctx` to list the registered enums. It is not here: the
registry is filled at run time and `ctx` reads code, so telling an agent which values exist is
scanner work. That, and the same pending item spec 063 left behind, are being tracked
separately.

## 0.45.0 — 2026-09-08

Spec 063.

### Added

- **`auth.Policy` — the permission matrix as data**
  ([#100](https://github.com/emersonjoe/trilha/issues/100)). A role list answers "is this
  person an admin"; what an application asks is "may this person edit documents", and that
  answer is a matrix: role × module × level. `RequireFunc` was the right hook and the wrong
  blank page — whoever gets `func(*User, *Ctx) bool` writes
  `u.HasRole("admin") || (u.HasRole("analyst") && module == "docs")` on the third screen and
  gets it wrong on the fourth.

  Declared once, it answers in the four places the application repeats itself: the middleware
  that guards (`RequirePolicy`), the button that hides (`Can`), the 403 that explains, and the
  screen that edits it (`ui.PolicyGrid` with `auth.BindPolicy` on the other side).

  The order of `Levels` is the whole meaning — `manage ⊇ edit ⊇ view` is what lets a cell hold
  one value instead of three booleans — and a module a role does not name is a module it cannot
  reach: the absence is a denial, never an inheritance, so a role that was deleted loses access
  rather than inheriting somebody else's.

  The 403 says what was missing (`needs edit on docs`), because that sentence is what the
  person repeats to whoever administers the application; a bare "forbidden" turns a two-minute
  fix into a support thread.

  For a matrix people edit, `auth.PolicyStore` (two methods) and `auth.PolicyFrom` read the
  roles from a table while the modules and levels stay in the code — one is the shape of the
  application, the other is what an administrator invents on a Tuesday. `PolicyFrom` returns a
  snapshot on purpose: a value that changed underneath a request would let one request answer
  twice, allowed at the middleware and denied at the button.

- **`ui.PolicyGrid`** — the administration screen, without JavaScript: one row per role, one
  column per module, a select of levels per cell, fields named `grant.<role>.<module>`. It
  takes a four-method interface and not `auth.Policy`, because the kit must not drag
  authentication into every application that draws a button.

- **`trilha audit` warns about a module no route requires.** The matrix says the area is
  protected; if nothing asks for it, the protection is a sentence in a file.

### Note for whoever read the issue

The proposed `var Middleware = auth.RequirePolicy(...)` does not work: `middleware.go` has to
export a *function* with the middleware signature, and a var of the right type is not one — the
scanner says so, in those words. The documented idiom is two lines, and the example uses it.

## 0.44.0 — 2026-09-08

Spec 062. Three things that only showed up when 0.41.0–0.43.0 was run against a real
application instead of the fixture.

### Fixed

- **`auth.CheckPBKDF2` reads the hash a Python app writes by hand**
  ([#92](https://github.com/emersonjoe/trilha/issues/92)). `auth.Sessions` promised that an
  existing users table stays valid without a password migration, and then read only Django's
  spelling. The table that asked for the feature is not Django's: `hashlib.pbkdf2_hmac`
  returns bytes and no format at all, so an app that uses neither Django nor passlib picks
  one, and it picks `pbkdf2$<iterations>$<salt hex>$<digest hex>`. Three differences, and each
  one alone was enough — the prefix, the salt that is hex decoded to bytes before the
  derivation, the digest in hex. A login that refuses the right password is the worst way to
  fail: it looks like the person typing got it wrong. `CheckPBKDF2` now reads both spellings,
  told apart by the prefix; `HashPBKDF2` keeps writing one. SHA-256 only, comparison still
  constant-time, a hash it cannot read still `false` and never a panic.
- **`trilha client` gives back a pointer for `Optional[T]`**
  ([#95](https://github.com/emersonjoe/trilha/issues/95)). Pydantic writes every optional
  field as `anyOf [T, null]`, which is not a union — it is "T or nothing" — and in a FastAPI
  document it is the most common shape there is: 39% of the fields measured. Carrying those
  as `json.RawMessage` made the caller marshal by hand exactly where the generated client was
  supposed to help. Two members with one of them `null` now become `*T`; a real union — two
  types, or three members — stays `json.RawMessage` and stays in the report.
- **`trilha migrate next` reads the component beside the page**
  ([#93](https://github.com/emersonjoe/trilha/issues/93)). Three faults, all of which sent the
  agent to the wrong screen first. The classification read only `page.tsx`, and in a real Next
  app the page is thin: a fifty-line page importing three hundred lines of pointer handling
  came back as the easiest class there is. It now follows relative and `@/` imports — three
  levels, thirty files — runs the signals over all of them, and the printed reason names the
  file that produced the signal, `C — pointer (fluxos/FlowCanvas.tsx)`. The size column adds
  them up, because a fifty-line page in front of a three-hundred-line component is not a
  fifty-line port. Dropping a file is now `upload` and not `pointer` — the two signals
  together are what tell a drop area from something being dragged — so the upload screen stops
  landing in class C. And `apiGet<DocsResponse>("/x")` is a call again: the generic made the
  Calls column of whole screens come back empty, which is the column that says which endpoint
  of the generated client to use.

## 0.43.0 — 2026-09-08

Spec 061, the first of the two pieces of
[#50](https://github.com/emersonjoe/trilha/issues/50).

### Added

- **`trilha mcp` — the project as tools, over stdio.** An agent with a shell does not need
  this; `trilha ctx --json` already is the answer, which is why the issue left it for last.
  This is for the agent that has no shell — a chat client, an editor that speaks MCP and
  nothing else — and it offers what the commands already answer: `describe_project`
  (`trilha ctx --json`), `routes`, `check` (`trilha check --json`), `ui_describe` (the
  catalogue the binary already carries, so it needs neither a process nor a project) and,
  with `--write`, `generate`.

  Every tool is a wrapper, and the end-to-end test holds it to that: the tool answers what
  the command answers, byte for byte. There is no second implementation to drift.

  Point a client at it with `{"command": "trilha", "args": ["mcp"], "cwd": "/path/to/project"}`.
  The `cwd` is what decides the project, and nothing the model sends can change it.

  **It is read-only unless you ask otherwise.** Without `--write`, the tool that writes files
  is not registered at all — it is absent from `tools/list`, so a call for it comes back
  `unknown tool` rather than as a refusal a model can argue with. It never uses a shell:
  every command is a program plus an argument slice. Every argument is checked against an
  allowlist before it can reach a command line, so `/../../etc/passwd`, `/x; rm -rf /` and
  `--force` stop with the reason and without running. One command at a time, each with a
  deadline (ten minutes for `check`, which runs your suite) and a 1 MiB cap on output. No
  network. Every call that does run is written to stderr first — stdout belongs to the
  protocol — so you can watch what the agent asked for.

  Reference in both languages, and `AGENTS.md` now says which of the two to reach for: if you
  have a shell, run the command.

### Not yet

The other half of #50, a hosted documentation server answering `search_docs` / `get_page` /
`get_recipe`, is still open. Its source is the same Markdown the site is built from — about a
megabyte — and putting that inside the CLI binary to answer questions about a project it is
not part of is the wrong trade; `internal/uidoc` already records that constraint by shipping a
generated catalogue instead of the source. Serving it needs somewhere to run, and the site is
static on GitHub Pages: that is a hosting decision, not code.

## 0.42.0 — 2026-09-08

Spec 060. One thing the 0.41.0 island channel shipped twice.

### Changed

- **The island runtime is a kit file, `public/ui.island.js`, and `Ctx.Island` links it with a
  `<script src>`** instead of writing an inline script. The channel handed to a mount function
  existed in two places — minified inline in `island.go` for the page without the kit, and
  readable in `ui.js` for the island arriving inside a swapped fragment — because neither one
  could reach both cases. They had already drifted: only the `ui.js` copy restored focus,
  returned the caret to the field in use, hydrated what came back and ran the transition, so
  what `island.swap` did depended on whether the page happened to load the kit. A file is
  reachable from both, so there is one implementation now, and `island.swap` chooses
  `window.ui.swap` when the kit is there and replaces directly when it is not.

  Two things follow. There is **no inline island script left**, so `script-src 'self'` is all
  the CSP needs for this and the nonce is one requirement lighter; and the runtime is cached
  with a content hash instead of travelling in every response that has an island. `ui.js` lost
  4.1 KB.

  **Migration**: a project that already uses `c.Island` needs `trilha ui` once, to write the
  new file. `trilha audit` — and so `trilha check` — fails with a critical when a project calls
  `c.Island` without it, because the failure is silent otherwise: the fallback shows and
  nothing happens.

### Added

- **`trilha.IslandRuntime`** — the kit file name the script tag points at.

### Removed

- **`window.ui.mountIslands`** from the kit's public JavaScript. Mounting belongs to the
  runtime; a test fails if the channel or the mounting comes back into `ui.js`. The test that
  used to compare the two copies string by string is gone with them — a test whose job is to
  hold two implementations in step is a symptom, and it did not hold.

### Fixed

- **The suite runs on Windows again** ([#88](https://github.com/emersonjoe/trilha/issues/88)).
  The `windows` job failed on the 0.41.0 release commit with the error 0.39.2 had fixed: four
  new e2e tests build the CLI and then execute it without the extension Windows requires. The
  product was never affected. Four tests forgetting the same thing at once is a sign the
  knowledge was in the wrong place, so `buildCLI` now owns it and the eighth test cannot get
  it wrong.
- **`trilha migrate next` and `trilha client` print a path the way the rest of the CLI does**.
  Both were writing the native separator, so a migration report on Windows listed routes as
  `app\page.go` while `trilha new` writes `app/api/hello/route.go` and `trilha vendor` already
  calls `filepath.ToSlash` on its own line.

## 0.41.0 — 2026-09-08

The release of the app that already exists somewhere else. An API in another language keeps
answering behind `Config.Upstreams` while Go takes it over one endpoint at a time; the users
table that is already there logs people in without OIDC; `trilha migrate next` writes the
`app/` skeleton of a Next.js project and `trilha client` turns the API that stayed where it
is into Go types. The other half is the screens an internal app is made of — a listing whose
whole state lives in the URL, a fragment that refreshes itself, a shell, a dashboard, forms
that grow — and the island, which can now talk back to the server.

### Added

- **The island talks back: `island.post`, typed props and vendored modules**
  ([#70](https://github.com/emersonjoe/trilha/issues/70)). An island could render and it could
  read its props, and that was the end of it: writing back meant rediscovering the CSRF token
  the framework already mints, the headers it already agreed on and the error shape it already
  answers with — in every island, by hand. The mount function now takes a third argument:
  `export default function (el, props, island)`. `island.post(url, data)` sends JSON with the
  token on it and gives back what the route answered, `island.get` reads, `island.send` covers
  the other methods, `island.swap(url, id)` replaces a fragment the way a link with a target
  does, `island.csrf()` is the token and `island.signal` is an `AbortSignal` aborted when the
  element leaves the page, so an island swapped out of a fragment stops writing to what is no
  longer there. A `422` arrives as an `IslandInvalid` whose `.fields` is the same object a form
  would have shown, anything else as an `IslandError` with `.status` and `.detail`, and a
  `Trilha-Location` is followed as a navigation — POST → redirect → GET from an island too. All
  of it lives in the loader that already ships with the first island of a response: no second
  module to download, and `ui.js` did not grow. The double-submit cookie is `HttpOnly` on
  purpose, so the token reaches the island written into the element as `data-trilha-csrf` — the
  same token `CSRFInput` puts in every form of that response.
- **`trilha gen` writes `public/islands.d.ts`**
  ([#70](https://github.com/emersonjoe/trilha/issues/70)). The generator reads the `c.Island`
  calls in `app/` and writes one TypeScript interface per props struct, the map from module
  path to props, and the `island` object itself, so an editor checks both sides of the boundary
  without anybody writing the types twice. Field names come from the `json` tags, a pointer or
  an `omitempty` is optional, an embedded struct is flattened the way `encoding/json` flattens
  it, a struct that points at itself stays a name. Props given as a map literal or a variable
  have no name to hang a type on: the island is still declared, typed `unknown`, and the
  command says so out loud. `gen --check` compares the file like it compares `trilha_gen.go`,
  and an app whose last island is gone loses the file.
- **`trilha vendor`: one JavaScript module, downloaded once and pinned**
  ([#70](https://github.com/emersonjoe/trilha/issues/70)). `trilha vendor preact@10.19.3`
  writes `public/vendor/preact.js` and records the name, the version, the sha256 and the URL in
  `vendor.lock`, which is committed. It resolves nothing — no dependency tree, no
  `node_modules`, no install step — because a module that needs a resolver is the wrong module
  for an island. `--check` re-hashes the files in CI, `--from` and `TRILHA_VENDOR_BASE` point
  the download somewhere other than the default `https://esm.sh`, and `trilha audit` warns
  about a file under `public/vendor/` that `vendor.lock` does not name. None of this is a
  dependency of the framework: the file is served like any other asset and the island imports
  it by path. New recipe, in both languages: *A React component as an island*.
- **`trilha.RequireCSRF`**, the middleware for the route that answers an island. A `route.go`
  is an API and an API does not check the token, because its client carries a bearer token
  rather than a cookie; an island is the exception, because its client is the page. Putting it
  in the route's `middleware.go` asks for the token without turning the route into a page — the
  errors stay `problem+json`, which is what the island can read — and `trilha audit` reads it
  as the answer to its open-writes warning instead of one more case of it.

- **The API that stayed where it is becomes Go types: `trilha client`**
  ([#61](https://github.com/emersonjoe/trilha/issues/61)). Trilha wrote the OpenAPI document
  of its own routes; it could not read anybody else's. A migration in phases — the front
  becomes Trilha, the API stays put — meant the page had `map[string]any` where the shape of
  the answer should be, and the only source of truth for that shape was somebody's Python.
  `trilha client openapi.json` (a URL works too) writes one deterministic file, committed like
  `trilha_gen.go` and checked in CI with `--check`: a struct per schema with `json` tags and
  the `validate` tags of spec 027, so the same type is the answer of the API and the `Bind` of
  a form; a method per operation grouped by tag, with path parameters in the signature, query
  parameters in a struct, an upload as `io.Reader` that streams instead of buffering, and a
  binary answer as the `*http.Response`, which is what `c.Pipe` wants. A status outside 2xx is
  an `*Error` carrying the `Detail` of `problem+json` or of the `{"detail": ...}` a FastAPI
  writes, and `New(base, WithHeader(...))` is the only place a credential appears — the client
  keeps none of its own. `allOf` is flattened, a `$ref` that closes a cycle becomes a pointer,
  and what the generator will not guess at — `oneOf`, a schema with no type, an operation with
  no `operationId` — comes through as `json.RawMessage` or an invented name, each one a line
  of the report rather than a silent decision. The generated file imports the standard library
  and nothing else, not even Trilha, so it also runs in a job and in a test. The recipe *An app
  in front of an existing API* now has both halves side by side: the page reading through the
  client, the islands reading through `Config.Upstreams`, one session token for both.

- **The first day of a migration is one command: `trilha migrate next`**
  ([#59](https://github.com/emersonjoe/trilha/issues/59)). Moving a Next.js app used to start
  with a week of folder archaeology — which routes exist, which pages are really client, what
  each one calls — before a single screen could be ported. The command reads the project and
  writes the two mechanical halves: the tree of `app/`, one Go file per screen with the names
  Trilha expects (`[id]` → `id_`, `[...path]` → `path__`, `(group)` → `group-`, `not-found` →
  `not_found.go`), and a `MIGRATION.md` with a row per screen — source file and its line
  count, where it landed, the URL, whether it was `'use client'` and with which hooks, the
  endpoints it called, and which of three shapes it probably is: **A** a form or list with no
  island, **B** a page with one island, **C** an app that really is a client. The suggestion is
  printed with the reason that produced it, and the same reason is a doc comment above the
  function, so whoever ports the screen reads it where the work happens. What has no
  equivalent here is a report line rather than a file that lies: loading states, templates,
  parallel and intercepting routes, `middleware.ts` and the rewrites in `next.config`, each
  with the sentence saying what takes its place. The skeleton compiles as it is — `trilha
  gen`, `go build` and `go vet` pass on it with no edits — nothing is overwritten without
  `--force`, and `--dry-run` prints the report without touching the disk. The screens
  themselves are not translated: the body of a page is business logic, and the cookbook page
  *From Next.js to Trilha* is the reference for porting it by hand.

- **The kit answers what it has: `trilha ui describe`, and the guide for whoever comes from
  Next.js** ([#73](https://github.com/emersonjoe/trilha/issues/73)). Writing a screen with the
  kit meant knowing 137 names by heart or opening `ui/` and reading. `trilha ui describe`
  prints the catalogue — every component grouped, one line each — and `trilha ui describe
  Field` prints the signature, what it is for, the fields of the options struct, an example
  and the symbols the documentation cites; the name may be typed `Field`, `field` or
  `ui.Field`, an unknown one exits non-zero with the closest matches, and `--json` hands the
  whole thing to a tool. The catalogue comes from the kit's own doc comments through
  `internal/uidoc`, is generated by `make golden` and committed, so it ships inside the binary
  and cannot describe a version of the code that no longer exists; two tests keep the source
  honest — every exported symbol has a doc comment, and everything whose signature is not
  self-explanatory has an example. The new cookbook page, *From Next.js to Trilha*, is the
  other half of the same problem: the React pattern you reach for without thinking —
  `useEffect` + `fetch`, `useSearchParams`, `setInterval`, `toast()`, `useState(open)`,
  `dangerouslySetInnerHTML` — beside the line of Go that replaces it, with the Go half
  compiled from `examples/cookbook/next.go`.
- **Markdown that cannot become markup, and a chat that is two calls: `ui.Markdown`,
  `ui.Chat` and `ai.Serve`** ([#72](https://github.com/emersonjoe/trilha/issues/72)). A model
  writes Markdown, and until now the app had two choices: `h.Pre`, which is ugly, or `h.Raw`
  around a converter, which hands the page to whoever wrote the text. `ui.Markdown` returns
  `h.Node`, not a string — paragraphs, emphasis, headings (demoted to `<h3>` so they do not
  compete with the page), lists, quotes, inline and fenced code, GFM tables, links and breaks
  — so the escaping is structural and not a rule somebody has to remember. There is no raw
  HTML and no way to turn it on; a link only stays a link for `http`, `https`, `mailto` and
  relative addresses, an external one carries `rel="noopener nofollow ugc"`, and images are
  opt-in with the URL validated either way. A golden over a fixed corpus and a fuzz target
  hold the line: no input produces a tag this package did not write.
  `ai.Serve(c, client, agent)` is the route half of a chat — it reads `{message, history}`,
  runs the agent and emits `text`, `tool_call`, `tool_result`, `handoff`, `done` and `error`
  with those names, and answers the whole thing at once when the client did not ask for
  `text/event-stream`, which is the request that arrives when JavaScript is not there. The
  history stays with the app: the framework keeps no chat session, and `MaxHistory` caps what
  the browser can send back. `ui.Chat` renders the bubbles, the field and the `aria-live`, and
  `ui.chat.js` (opt-in, like the other kit scripts) reads the stream; what the visitor typed
  is always text, and the assistant's answer is rendered when the message ends, which is what
  `ui.ChatHTML` is for. `examples/assistente` has no JavaScript of its own any more and its
  chat route is one call.

- **Sending a file back: `c.Attachment`, `c.Inline`, `c.AttachmentFile`, `c.InlineFile` and
  `c.Pipe`** ([#71](https://github.com/emersonjoe/trilha/issues/71)). `Ctx` could receive a
  file and had no way to send one, so every download was the same six lines of header written
  again, and one of them was always the one that matters. The name is sanitised like an
  upload's and goes out twice — percent-encoded `filename*=UTF-8''` and a quoted ASCII
  `filename` — so an accent survives and a quote or a newline cannot add a parameter of its
  own. An empty type is detected from the first 512 bytes, with the extension allowed to
  sharpen it inside the same family and never to overrule it, and `nosniff` always goes out.
  `Inline` accepts only what a viewer renders — PDF, image (not SVG), audio, video, plain text
  and CSV — and refuses HTML, SVG and XML as a programming error rather than serving a
  document with script from the app's own origin; the `<iframe>` still needs `frame-src
  'self'` in `Security.CSPExtra`, which `Inline` will not add from below. An `io.ReadSeeker`
  gets `Range`, `If-Range`, `304` and `HEAD` through `http.ServeContent`; anything else
  streams and promises nothing. Every send clears the write deadline. `c.Pipe(res)` hands
  another service's answer to the browser: the status, a closed list of headers and the body
  in stream — never `Set-Cookie`.

- **A field that searches, and an area that takes several files at once**
  ([#67](https://github.com/emersonjoe/trilha/issues/67)). `ui.Combobox` is a text field over
  a list: the person types, the server searches, and what the form sends is a hidden field
  with the chosen value, so the round trip after a 422 comes back with the label written and
  the value intact. A short list is filtered in the browser with no request; a long one names
  a `Source` route that answers `ui.ComboboxOptions` — only the `<li>`s — and `With` carries
  the other fields of the form into the query, which is how a city list narrows to the state
  that is selected. It is a real listbox: arrows, Enter, Escape, `aria-activedescendant`, and
  without JavaScript it is a text input the server resolves against the same list.
  `ui.Dropzone` puts a drop area over a file input and a queue under it, one line per file;
  with `ui.UploadTo` the queue sends one file per request, so each line gets its own progress
  and its own message. `c.Files(field, FileRules)` is the other half: it applies the rules of
  `c.File` to every file the field carries, names a failure by position — `files[2]` — and
  refuses the whole request over `FileRules.MaxFiles` before a byte is read. Without
  JavaScript the same form posts every file at once, into the very same handler.

- **A form that grows: lists of sub-records, key/value matrices and a schema that comes as
  data** ([#69](https://github.com/emersonjoe/trilha/issues/69)). `Bind` fills a `[]Row` from
  `items[0].name`, `items[1].name`… and a `map[string]int` from `perm[docs]=2`, and the name
  of the input is also the key of the message, so `ui.Errors(errs, "items[1].qty")` reaches
  the field the person is looking at — `BindJSON` produces the very same key. An index nobody
  sent is not a row: sparse indices are compacted in numeric order and the message names the
  position the form is about to draw again; nothing is allocated by index, so
  `items[9999999999]` costs one row, with `maxitems` as the ceiling when the tag has one and
  `trilha.MaxItems` (1000) when it does not. Three rules count a collection — `minitems`,
  `maxitems`, `lenitems` — and they are the exception to "an empty value skips the rule". For
  the form that is not in the code at all, `trilha.Schema` is a list of `SchemaField` that
  decodes straight from JSON, `trilha.BindSchema` reads it through the same validation and
  answers the same `FieldErrors`, and `ui.SchemaForm` draws `text`, `textarea`, `number`,
  `date`, `datetime`, `select`, `checkbox`, `file`, `signature` and `display` inside a
  `<form>` that stays the app's. A schema with an unknown type or a pattern that does not
  compile is a plain error, never a 422.

- **`Config.Upstreams`: an app in front of an API that already exists**
  ([#60](https://github.com/emersonjoe/trilha/issues/60)). A URL prefix is forwarded to
  another service — the `rewrites` of a Next.js app — plus the two things a rewrite has no
  place for: the credential of the session, injected by `Upstream.Headers` into the outbound
  request, and the CSRF token, required on writes as on any other write of the app. The
  target lives in the configuration and no part of the request can move it; the
  `Authorization` the browser sent is dropped, so nobody talks to the API with a `Bearer` of
  their own. The body streams both ways, past `MaxBodyBytes` and the write deadline; the
  upstream's `Content-Type`, `Content-Disposition`, `Cache-Control` and `ETag` come back
  intact, with Trilha's security headers standing where the upstream said nothing;
  `X-Request-ID` and `traceparent` cross so the two logs are about the same request. A
  `route.go` of the app answers before the prefix, which is what lets an API move to Go one
  endpoint at a time. A dead upstream is 502 and a slow one 504, both `problem+json`.
- **`auth.Sessions`: a session without OIDC**
  ([#62](https://github.com/emersonjoe/trilha/issues/62)). The same `*Auth`, without a
  provider, for an app whose users are a table of its own: `Login(c, *User)` opens the
  session after the app checked the password, and `Require`, `RequireRole`, `Optional`, the
  `Store`, the rotation of the identifier and the idle window are the code that was already
  there. `Start` and `Callback` answer a clear error instead of dying on a nil provider, and
  `Logout` clears the session and lands.
- **`User.Extra map[string]string`** carries what a claim cannot say — the token an upstream
  injects, the tenant — and travels where the rest of the session travels.
- **`auth.HashPBKDF2`, `auth.CheckPBKDF2` and `auth.PBKDF2`** in the format Django and
  `hashlib.pbkdf2_hmac` write (`pbkdf2_sha256$iterations$salt$hash`), so an existing users
  table stays valid without a password migration. Constant-time comparison; a hash the
  function cannot read is a false, never a panic.
- **`Options.OnLogin`** runs inside `Login` and `Callback` with the session not yet written,
  and its error stops the login.
- **`(*Auth).RequireFunc(pred)`** guards a subtree with a rule the app writes — a matrix of
  module and level, a tenant, the owner of a record — which is the shape `RequireRole` cannot
  express. Anonymous never reaches the predicate.
- **`examples/local-login`**: the two of them together, which is the shape of most
  migrations — own users, own login, and `/api/` forwarded with what that login stored.
- **`trilha.ListParams`: page, ordering, filter and search live in the URL**
  ([#63](https://github.com/emersonjoe/trilha/issues/63)). Embedded in the struct `c.Bind`
  fills, it comes out with `Page` and `PerPage` already clamped (`DefaultPerPage` 20,
  `MaxPerPage` 200), `Dir` normalized to `asc`/`desc`, and the rest of the query kept, so
  `Href("page", "3")` and `PageHref(3)` write the next address without losing the filter that
  was already there. `Offset()`, `Limit()` and `Asc()` are what the repository asks for, and
  `Restrict(cols...)` turns a `sort` from the address into a column name someone declared —
  a crooked URL answers unordered instead of reaching the query.
- **`ui.DataTable(c, cols, rows, state)`** draws the whole screen from that: sortable headers
  as real links (with `aria-sort` on the one in force), the filter as a `<form method=get>`,
  pagination, the count, an empty state, an optional bulk-action bar, and rows that are
  clickable in CSS alone. With `ListState.ID` set, every link and the form are already
  `ui.Swap` targets, so ordering a column swaps the table and nothing else. It ships no
  JavaScript of its own.
- **`ui.Poll`, `ui.Live` and `ui.On`, with `ui.live.js`**
  ([#64](https://github.com/emersonjoe/trilha/issues/64)). `ui.Poll("6s", src)` refreshes a
  fragment on a clock the server owns: `c.PollEvery(d)` changes the interval and
  `c.PollStop()` ends it, both in the answer's own header, and the script pauses on a hidden
  tab, refreshes at once when the tab comes back, refuses to replace a fragment holding the
  focus, honours `Retry-After` and backs off to a minute on errors. `ui.Live(src)` opens one
  `EventSource` per page and `ui.On(name, src)` refreshes the fragment when an event by that
  name arrives — `Stream.Notify(name)` sends it, carrying the name of what changed and never
  the HTML, so the fragment is fetched with the session and the permissions of whoever is
  watching. A page that polls or listens loads `ui.LiveScript(c)` once.
- **`Pages.Attrs`** puts the same attributes on every page link, which is how `ui.DataTable`
  paginates inside a fragment.
- **`ui.Shell`: the frame of an internal app**
  ([#65](https://github.com/emersonjoe/trilha/issues/65)). Sidebar with groups, header, user
  menu and the screen in the middle, composed out of `ui.Sidebar`, `ui.Nav`, `ui.Menu` and
  `ui.ThemeToggle` rather than out of a new primitive. The active item is the longest `Href`
  that prefixes the current path, so `/items/42/edit` lights up `/items`; `Hide` leaves an
  item out of the HTML and says so — hiding a link is cosmetics, the middleware at the root
  of the folder is the rule. Collapsing stamps a class on `<html>`, is remembered in
  `localStorage` and is read back by the script `ui.Head` already emits, so nothing flashes
  on the first paint and no asset was added; on a narrow screen the same class turns the
  sidebar into a drawer. `ui.PageHeader` is the title of the screen inside the shell, with
  `ui.Back` as the way back.
- **`ui.Stat`, `ui.Bars`, `ui.Sparkline` and `ui.Donut`: a dashboard with no charting
  library** ([#68](https://github.com/emersonjoe/trilha/issues/68)). Server-side SVG that
  arrives with the page, prints, and works with JavaScript off. `ui.Datum` carries the value
  the drawing measures and the `Text` a person reads, because the framework has no locale and
  money is formatted by the app. Colours come from the theme (`--chart-1` to `--chart-5`).
  Every chart also renders an invisible table with the same numbers, which is what a screen
  reader reads — the SVG is `aria-hidden` unless `ui.ChartTitle` gives it a name. An empty
  series, a series of zeros and a single point each have a defined drawing.
- **`trilha new --template app`**
  ([#65](https://github.com/emersonjoe/trilha/issues/65)). A second shape for a new project:
  login with `auth.Sessions`, a middleware at the root of `app/` that protects the whole
  tree, the shell, a dashboard with the charts, a listing with `ui.DataTable` and an entity
  with create, edit and delete — with its own tests. It comes green: it compiles, `trilha
  check` passes and `go test ./...` passes without an edit. `blog` remains the default.

### Changed

- **`trilha audit` looks at the proxy and the login**: a `Target` written as `http://` to a
  host that is not this machine is critical (the session credential crossing a network in
  the clear); an upstream with no `Headers` in an app that requires a login, and a `Login`
  with no rate limit, are warnings.
- **`trilha audit` looks at the open stream**: a `ui.Live` in an app with no `Require`,
  `RequireRole` or `RequireFunc` anywhere is a warning — a stream open to anonymous is a
  channel that says when something happened to whoever is listening.
- **`trilha ui` writes six files**: `ui.live.js` joins `ui.theme.css`, `ui.css`, `ui.js`,
  `ui.nav.js` and `ui.upload.js` in `public/`.
- **The scaffold templates are split into `base/` and one folder per shape**, so a new shape
  is a folder and not a fork of the generator. `scaffold.Data.Template` and
  `scaffold.Templates()` name them; an unknown one is a message, not a stack trace.
- **`ui.js` hands the island the same third argument the loader does.** Since 0.40.0 the kit
  also mounts an island — the one that arrives inside a swapped fragment — and it runs first,
  so on a page that uses the kit the kit is what a module meets. It was calling
  `mod.default(el, props)`, which would have left `island` undefined exactly where the
  fragment story is most useful. The two implementations are one protocol, and
  `TestIslandChannelIsTheSameOnBothSides` compares them piece by piece so they cannot drift
  apart quietly.
- **The asset budget goes to 28 KB for `ui.js` and 30 KB for `ui.css`** (FR-007). The island
  channel is 1.2 KB of the first; the combobox, the prose rules `ui.Markdown` needs and the
  bubbles `ui.Chat` needs are the rest. This is the one duplication the kit accepts: an
  island cannot know which of the two mounted it.

### Documentation

- The `ctx` reference gained **Sending a file** in both languages, and `SECURITY-MODEL.md`
  gained the three rows a download is: a type the browser may re-interpret, a name that writes
  a header, and another service's headers landing on this app's session.
- The `ui` reference gained a **Combobox** section and the dropzone next to the progress bar,
  the `ctx` reference gained `Files` and `FileRules.MaxFiles`, and the uploads recipe gained
  **Several at once** — all in both languages.
- New reference page **Upstreams** and the recipe **An app in front of an existing API**, in
  both languages; the auth reference gained the session-without-OIDC section, and
  `SECURITY-MODEL.md` says what changes when the credential lives inside the app.
- New reference pages **Listings** and **Live**, the recipe **A listing that filters, orders
  and paginates**, and the `ui` reference updated, all in both languages; `AGENTS.md` gained
  the two things not to hand-write — a listing screen and a `setInterval`.
- New reference pages **Shell** and **Charts**, and the `--template` section of the CLI
  reference, in both languages.
- The validation reference gained **Lists and matrices** and **A form that comes as data**,
  the forms chapter gained **When the form grows**, and `examples/cadastro` gained a list of
  dependants and a screen whose schema is JSON — all in both languages.

## 0.40.1 — 2026-09-08

### Fixed

- **The `fuzz` job no longer fails by accident**
  ([#86](https://github.com/emersonjoe/trilha/issues/86)). Twice, on different targets, it
  reported `context deadline exceeded`: the `-fuzztime` deadline landing inside an iteration,
  which `go test` reports as a failure of the target. Nothing had been found — the target
  changing between the two is what says the problem was the arrangement and not the code
  under test. `scripts/fuzz.sh` now tells the two apart, and they are tellable apart: a real
  finding writes a file into `testdata/fuzz/<Target>/` and says where it wrote it. With all
  three signals pointing at the deadline the target runs a second time; failing the same way
  twice is reported as what it is, because a genuine hang repeats. A job that fails at random
  teaches people to re-run without reading, and this one is the only barrier the repository
  has against malformed input.

Nothing in the framework changed: there is no reason to upgrade an application for this
release.

## 0.40.0 — 2026-09-08

Spec 057, from a field report: someone who came from years of React, ran Go + templ + htmx in
production for six months and wrote down what they learned. The compliments describe what
Trilha already is; the two complaints are this release.

### Added

- **`ui.Indicator(id)`, and a threshold that keeps it from blinking**
  ([#81](https://github.com/emersonjoe/trilha/issues/81)). An element marked as the indicator
  for a target stays hidden and appears only once the request for that target has been in
  flight past 120 ms — `ui.PendingAfter(ms)` on the trigger changes it. Showing a spinner for
  the 40 ms answer is the flicker people complain about, not a courtesy, so nothing is marked
  before the threshold: a fast answer leaves the page exactly as it was. Several indicators
  may watch the same target.
- **`ui.Spinner(attrs…)`** — a turning ring sized by the font it sits in, hidden from
  assistive technology because the waiting is announced by `aria-busy` on the target.
- **`ui.NoTransition()`** — turns off the crossfade on one trigger.
- **`trilha:pending` and `trilha:settled`** fire on `document` with `detail.target` and
  `detail.id`, for what CSS cannot do.
- **Two chapters, in both languages**: *The ceiling* / *O teto* — where the swap model stops,
  the signs that you are above it, and the rules that keep an island from quietly growing
  into a SPA ([#83](https://github.com/emersonjoe/trilha/issues/83)); and *From htmx and
  templ* / *Vindo do htmx e do templ*, a translation table for people who already made both
  decisions, including what has **no** equivalent — out-of-band swaps, polling triggers,
  event triggers ([#84](https://github.com/emersonjoe/trilha/issues/84)).
- **`/blog/ordem` in `examples/blog`** — drag to reorder, the order saved by the same
  `POST → redirect → GET` the rest of the app uses, and ↑ ↓ buttons that keep the screen
  usable from a keyboard and with the module blocked.

### Fixed

- **An island that arrives inside a swapped fragment now mounts**
  ([#82](https://github.com/emersonjoe/trilha/issues/82)). It only did when the page already
  had an island: the loader `Ctx.Island` writes travelled with the fragment as a `<script>`,
  and the DOM does not run a script inserted by `outerHTML`. So the island sat there with its
  fallback showing and nothing in the console — and the symptom disappeared when you reloaded
  to check. A swap only ever happens through `ui.js`, so that is what mounts what a swap
  brings in; both sides skip an element already marked `data-trilha-mounted`, so an island
  mounts exactly once.
- **A second click no longer sends the request twice.** A trigger whose target is already in
  flight is ignored, which also replaces disabling the submit button on the spot — itself an
  instant visual change on a fast answer.

### Changed

- **`aria-busy` on a swap target now obeys the threshold.** It used to be set the moment the
  request left, so the target dimmed on every answer, however fast. If you styled
  `[aria-busy]` yourself, the rule still applies — it just starts later.
- **A swap crossfades where the browser has `document.startViewTransition`**, and does not
  where it has none or where the system asks for less motion. `ui.swap(id, html, status)` now
  returns a promise, because the replacement may be running inside that transition.
- **The `ui.js` budget goes from 16 KB to 20 KB** (FR-007). The threshold, the transition and
  the island mounting are about 3.8 KB, and all three sit on the path a swap already takes —
  none of them could move into a file only the apps that use it download, the way `ui.nav.js`
  and `ui.upload.js` do. The kit copies in `site/` and `examples/blog/` were refreshed with
  `trilha ui --force`; the site had been serving a kit from before 0.39.0.

## 0.39.2 — 2026-09-08

### Fixed

- **The CLI works on Windows** ([#79](https://github.com/emersonjoe/trilha/issues/79)).
  `trilha dev` died on a fresh project with `exec: ".trilha\app": executable file not found
  in %PATH%` — pointing at a binary it had just built and that was sitting on disk. `go build
  -o <path>` writes the literal name it is given, so on Windows the output was `app` and not
  `app.exe`, and `exec.LookPath` only accepts a file whose extension is in `PATHEXT`. The
  three places that build a binary and then run it now ask for the extension the system needs:
  `trilha dev`, `trilha export`, and `trilha build` — for the default `bin/<project>` and for
  the name given to `-o`, so `trilha build -o bin/app` writes `bin\app.exe` instead of a file
  Windows will not execute. A name that already ends in `.exe` is left alone; Linux and macOS
  are untouched.
- **`TestFileSaveStaysInTheDirectory` no longer asserts Unix mode bits on Windows**, where
  `os.Stat` reports `0666` for any writable file.

### Changed

- **CI runs on `windows-latest` too.** Only `ubuntu-latest` ever ran, which is why a CLI that
  could not start on Windows shipped green. The suite could not have caught it either: the e2e
  harness builds `trilha-cli` and executes it, with the same missing extension.
- **`.gitattributes` pins the working tree to LF.** Git checks files out with CRLF on Windows
  by default — `actions/checkout` included — and the golden files are compared byte for byte,
  so without this every golden test fails on a stock Windows clone.

## 0.39.1 — 2026-09-06

### Fixed

- **`trilha audit` no longer reports metrics an app never exposes**. The item that guards
  the monitoring endpoint used to turn on for any `Metrics:` in the project source, and
  `cache.Options` has a field with that name that only picks the registry the counters go
  to. The reference app uses it, so `trilha audit` — and therefore `trilha check` — failed
  there with a critical that was never true. The item now looks at what actually opens the
  endpoint: `Config.Observability.Metrics`, as an assignment or in the literal, or
  `TRILHA_METRICS`.

## 0.39.0 — 2026-09-06

### Added

- **`trilha generate` writes the contract, not only the folder**
  ([#49](https://github.com/emersonjoe/trilha/issues/49)). `--methods GET,POST` writes one
  handler per method with `c.Param` already reading each parameter of the path; `--bind Type`
  makes the methods that carry a body call `c.BindJSON`, which is the 422 with the fields;
  `--form Type` writes a page's whole round trip (`CSRFInput`, a `ui.Field` per field, 422
  with the messages beside them, `POST → redirect → GET`); `--layout` writes the `layout.go`
  the folder above is missing. A type the project declares is imported from where it is; one
  it does not have is born in the route's package with example tags, and a name declared in
  two packages is refused with both paths.
- **`trilha generate test <url>`** writes the test beside the route, in its package, with one
  case per method the scanner finds and a body built from the `validate` tags when the type
  the handler binds can be read. Generating a route and its test leaves `trilha check` green
  with nothing edited by hand.
- **`--lang en|pt` for `generate`**, like `new`: it chooses the language of the comments in
  the skeleton. Identifiers, field names and error messages stay in English.
- **`func OPTIONS` is a handler like the others**
  ([#76](https://github.com/emersonjoe/trilha/issues/76),
  [#78](https://github.com/emersonjoe/trilha/issues/78)). The scanner knows the method,
  `MiddlewareOPTIONS` guards it, and a preflight stops falling into the 405 the fallback
  answers before any middleware runs. The router always routed it; only the scanner was
  short.
- **`var CORS = trilha.CORS{...}` in a `route.go`**: the cross-origin policy of that route
  alone, preflight included. `Config.CORS` is the whole app, and a discovery document under
  `/.well-known/` is three paths out of ninety — opening the other eighty-seven to reach
  them would trade a gap for a surface. A route that declares a policy decides alone, and a
  `func OPTIONS` written by hand still wins over it.

- **`c.Flash(kind, text)` and `ui.Flashes(c)`**
  ([#66](https://github.com/emersonjoe/trilha/issues/66)). The Trilha way of answering a
  form is `POST → 303 → GET`, and the redirect used to eat the news with it: `ui.Toast`
  existed, but only the *next* page could render it, and it had no way of knowing. `c.Flash`
  writes the message in a signed cookie of its own, read once and cleared, and the
  `ui.Flashes(c)` that replaces `ui.Toaster()` in the layout shows it. On a fragment answer
  there is no redirect to survive, so the messages travel in the `Trilha-Flash` header and
  `ui.js` shows them — the call in the handler does not change. Without `TRILHA_SECRET`
  nothing is written and the app says so once, like `SetSigned`.
- **`ui.Confirm(title, description)`** asks before a form is submitted, fragment forms
  included: `ui.js` holds the submit, builds the kit's `<dialog>` and lets it through only
  after the answer. The confirming button repeats the pressed button's label, and the other
  one says `Cancel` unless `h.Data("ui-confirm-cancel", "…")` says otherwise. It replaces the
  fifteen hand-written lines the `examples/blog` used to spend on "delete this post?" —
  `onclick="return confirm()"` was never an option, because the CSP forbids inline script.
- **`h.Maxlength`, `h.Minlength`, `h.Autocomplete` and `h.Inputmode`**
  ([#58](https://github.com/emersonjoe/trilha/issues/58)): four attributes that only came out
  of `h.Attr`, next to `Pattern` and `Required`, which are functions. In a form where one
  attribute is a loose string, that string is the one nobody proofreads. **`h.Attrs(...)`**
  groups attributes into one node, for a component that sets more than one on the element it
  is placed in.
- **`trilha.NonceFrom(r)` and `trilha.CSRFTokenFrom(r)`**
  ([#44](https://github.com/emersonjoe/trilha/issues/44)). The nonce and the CSRF token used
  to be reachable only through the `*Ctx`, which is to say only by whoever renders with `h`.
  A renderer that receives the `*http.Request` and nothing else — `html/template`, `templ`, a
  handler of your own — had to add a middleware of its own to see either. Both now answer from
  the request, and `""` outside a Trilha request.
- **`tmpl.Wrap`, `Shell.Node` and `tmpl.HTML`**
  ([#57](https://github.com/emersonjoe/trilha/issues/57)). `tmpl.Node` put a template inside
  a page; the way back did not exist, so an app migrating from `html/template` had to rewrite
  its shell before it could write one new screen in `h`. `Wrap(t, name, slot)` prepares the
  shell once, at package load, and `shell.Node(data, children)` renders it with the `h` node
  in the slot — no `template.HTML` written by the app, because what `h` rendered was already
  escaped and `tmpl` is the single place that says so. Preparing the shell up front instead
  of cloning it per request costs 8.3× less on the same 21 templates. A shell that never
  reaches the slot fails the render instead of quietly answering a page with no content.
  `examples/blog` keeps a working copy in `app/legado-`.
- **`c.Pattern()`** ([#42](https://github.com/emersonjoe/trilha/issues/42)): the template of
  the route that matched, `/blog/{slug}` where the path is `/blog/hello`. The router knew it
  all along and nobody could ask: a handler could read one parameter at a time and never the
  shape they came from. The access record now carries both — `path` for whoever is looking
  into a single case, `route` for whoever is counting, since an app with an id in the URL has
  one path per record and one route per screen. `LogRequest` already receives the `*Ctx`, so
  it gets the template without changing signature. Empty for what the fallback answered.

### Changed

- **`Kind` is inherited by the subtree**
  ([#43](https://github.com/emersonjoe/trilha/issues/43)). It was the one thing in the tree
  that was not: `layout.go` and `middleware.go` decide a whole branch, `var Kind` decided one
  leaf, so "this branch is pages, not an API" had to be repeated in every `route.go` — forty
  of them in one app that adopted the framework's CSRF. `var Kind` in the package of a
  directory now decides that directory and everything below it, deepest declaration wins, and
  `kind.go` is the file name for a branch root with no `route.go` of its own. This is not
  about how errors render: **`Kind` is what turns CSRF on**, and a write route born without
  the line was born without CSRF, in silence. A `page.go` route stays a page whatever the
  branch above says.
- **`trilha audit` reports the write that no `Kind` reaches**: a `route.go` with a body method
  in an app that also serves pages, with no `Config.CSRFForAPI`, accepts a form posted from
  another site. It is a warning, not a critical item — an app whose API client really is its
  own is a real thing, and failing its `trilha check` would repeat the mistake #77 fixed.

- **`trilha audit` asks whether the app signs anything**
  ([#77](https://github.com/emersonjoe/trilha/issues/77)). A missing `TRILHA_SECRET` is a
  warning, not a critical item, when nothing in the project calls `SetSigned`, `Signed`,
  `NewSigner`, sets `Config.Secret` or imports `trilha/auth`. `trilha check` stops at the
  first failure, so the gate the AGENTS file tells an agent to run was failing on a secret
  that would sign nothing — and `openapi`, the step that catches regressions, never ran. Set
  and too short stays critical: whoever set it meant to use it.
- **A method the router cannot take from a file is an error, not a silent discard**. `func
  HEAD`, `func TRACE` and `func CONNECT` in a `route.go` stop the generation with
  `E_UNROUTABLE_METHOD`, line and fix included (HEAD is answered by the `GET` handler since
  Go 1.22). `var CORS` in a `page.go` is `E_CORS_ON_PAGE`.

### Documentation

- **How to turn on the agent files in a project that already exists**. `--agents` is a flag
  of `trilha new`, so a project created before it needs `trilha agents` instead; the
  [migration recipe](https://emersonjoe.github.io/trilha/cookbook/migration) now carries the
  whole sequence, including the step that is easy to miss — running `trilha agents` again
  after every CLI upgrade, since `AGENTS.md` names the commands of the version that wrote it.
- **How to keep the old shell while the inside is rewritten**. The
  [migration recipe](https://emersonjoe.github.io/trilha/cookbook/migration) and the
  [tmpl reference](https://emersonjoe.github.io/trilha/reference/tmpl) now show the halfway
  state of a migration: the `layout.html` of the app that already exists, with the pages
  under it written in `h`.
- **What `Kind` decides, and where to say it**. The
  [file conventions](https://emersonjoe.github.io/trilha/reference/conventions) gained the
  section on inheritance, and the [security reference](https://emersonjoe.github.io/trilha/reference/security)
  the new audit warning. The `AGENTS.md` written by `trilha agents` says it too: it is the
  kind of rule an agent breaks by writing perfectly reasonable code.

## 0.38.0 — 2026-09-06

### Added

- **`/.well-known/` is a route** ([#75](https://github.com/emersonjoe/trilha/issues/75)).
  `app/.well-known/security.txt/route.go` answers `/.well-known/security.txt`. It is the
  single exception to the rule that a folder whose name starts with a dot is skipped — the
  place where RFC 8414, RFC 9728, RFC 8555, RFC 9116 and OpenID Discovery publish their
  documents. Inside it the conventions are the usual ones, and since `.well-known` is not a
  Go identifier the file declares another package name, as `app.css` already did. The
  exception is honored by the three scans of the project: the router, the type index behind
  `trilha openapi`, and the `trilha dev` watcher.

### Fixed

- **A route inside a dot folder no longer disappears in silence**
  ([#75](https://github.com/emersonjoe/trilha/issues/75)). A `page.go` or a `route.go` under
  a skipped folder used to leave `trilha gen` successful, the route absent and the app
  answering 404 with nothing to read. It is now `E_HIDDEN_ROUTE`, at generation time, naming
  the file and offering the fix: rename the folder, or start its name with `_` if it is
  parked on purpose. Only the dot is loud — `_x` and `testdata` are the documented way to
  keep a folder out of the routing.

## 0.37.0 — 2026-09-06

### Added

- **`trilha check`, the single gate**
  ([#48](https://github.com/emersonjoe/trilha/issues/48)). One command runs `gen`, `gofmt`,
  `vet`, `test`, `audit` (without the vulnerability scan, which needs the network) and
  `openapi`, in the order that fails cheapest first, and stops at the first failure: what comes
  after a broken build says nothing about the project, and the steps that never ran say so
  instead of pretending. `--fix` rewrites `trilha_gen.go` and the formatting before judging
  them; `--json` writes `{ok, steps, problems}` for a tool to read. The `openapi` step reads the
  title, version and server back from the existing `openapi.json`, so it never reports a
  staleness that is only a missing flag.
- **`trilha ctx`, the map of the project**
  ([#47](https://github.com/emersonjoe/trilha/issues/47)). Routes with their file, methods,
  parameters, layouts and middlewares; each API operation with its query, body and responses;
  the types those operations exchange; what `app/setup.go` provides; and whether
  `trilha_gen.go` is up to date — in one read instead of a dozen file openings. Compact
  Markdown by default, `--routes`, `--types` and `--all` to choose how much, `--json` for the
  same model as a document. The API section comes from the same inference behind
  `trilha openapi`, so the map and the document cannot disagree, and the output is
  deterministic: same tree, same bytes.
- Every scanner violation now carries its **line** and its **fix**: `app/page.go:3:
  E_NO_PAGE_FUNC: page.go must export func Page(...); found func Render`, with
  `→ rename the function to Page, ...` underneath. `trilha gen`, `trilha dev`, `trilha check`
  and `trilha ctx` all print it, and the sixteen codes are covered by a test that fails when a
  new one arrives without its conserto.
- `AGENTS.md` now opens with `trilha check` as the single gate and `trilha ctx` as the read
  that comes before opening files one by one, in both languages.

## 0.36.0 — 2026-09-06

### Added

- **`AGENTS.md` on request, never by default**
  ([#46](https://github.com/emersonjoe/trilha/issues/46)). `trilha agents` writes `AGENTS.md`
  and `CLAUDE.md` at the project root: the three conventions, every command and what each one
  checks, what not to do, and where the cookbook and the reference live. `trilha new --agents`
  does the same at scaffolding time. Without the flag a new project gets neither file — AI
  support is opt-in, as it should be for a framework that ships no dependency you did not ask
  for. `AGENTS.md` carries the same stamp the ui kit uses, so an untouched copy is refreshed
  by the next `trilha agents` and an edited one is kept until `--force`; `CLAUDE.md` is
  created once and never rewritten, because that file is where your own repository rules go.
- **`/llms.txt` and `/llms-full.txt` on the site**, both locales
  (`/llms.txt`, `/pt/llms.txt`, and the `-full` pair). The short one is an index of every page
  with its one-line description; the full one is the whole documentation as plain Markdown,
  code blocks intact, links rewritten to absolute. Both are generated from the same content
  the site renders, so they cannot drift, and both are written by `trilha export`.
- `App.Export` now writes a path whose last segment has a dot as the file itself, instead of
  `<path>/index.html`. That is what puts `llms.txt` in the static export, and it is the rule
  any `/robots.txt` or `/feed.xml` route needed.

### Fixed

- The ruler's own guard was accepting a fixture that does not compile as proof that the
  hidden test fails. `TestFixturesFailWithoutTheAgent` now demands `--- FAIL` — the hidden
  test actually running and failing — and treats a failure coming from `go vet` on the
  untouched fixture as a broken ruler, with a message saying so. `make bench-agent-dry` stops
  on it too, instead of printing an expected failure that was really a compile error.

### The ruler

`make bench-agent` before, `make bench-agent-agents` after — same fixture, same agent, same
model (Claude Code, Opus 4.8), three runs per scenario, median, 12/12 green on both sides. The
only difference is the `AGENTS.md` this release writes:

| Scenario | Turns | Cache read | Time (s) | Cost (US$) |
|---|---:|---:|---:|---:|
| `comments` | 39 → 32 (-18%) | 2241k → 1573k (-30%) | 421 → 328 (-22%) | 2.54 → 1.81 (-29%) |
| `contact-form` | 30 → 25 (-17%) | 1074k → 592k (-45%) | 185 → 120 (-35%) | 1.28 → 0.81 (-37%) |
| `cognito` | 18 → 13 (-28%) | 442k → 385k (-13%) | 73 → 73 (-1%) | 0.57 → 0.48 (-15%) |
| `pagination` | 16 → 15 (-6%) | 496k → 332k (-33%) | 101 → 70 (-31%) | 0.71 → 0.43 (-40%) |

Sixty lines of `AGENTS.md` take between 15% and 40% off the bill of a feature, and the cheapest
saving is the one the file was written for: the agent stops reading the project to find out
what the project already is. `bench/agent/RESULTS.md` has the full tables.

## 0.35.0 — 2026-09-06

### Added
- **The response headers can belong to the host**
  ([#52](https://github.com/emersonjoe/trilha/issues/52)). An app mounted inside a server
  that already answers for its responses now says so in one line:
  `Security.Delegated = true` writes none of the seven headers — not the six that had an
  `Off`, and not the `X-Content-Type-Options` that had none — so the host's
  `Content-Security-Policy` is the only one on the response. `Security.Nonce
  func(*http.Request) string` is the other half: `c.Nonce()` and `trilha.NonceAttr(c)` then
  carry the nonce the host already published in its own policy, instead of one this app
  invented that the browser has never heard of. An empty answer renders no attribute at all
  rather than `nonce=""`. `Delegated` is a decision and not a default — the zero value still
  writes every header, so a hand-written `Security{...}` cannot turn them off by omission —
  and the boot logs the delegation once.
- **The CSRF cookie, field and header have names you choose**
  ([#54](https://github.com/emersonjoe/trilha/issues/54)). `Config.CSRF` sets `Cookie`,
  `Field` and `Header`; an empty one keeps the constant it had, so renaming one is one line.
  Two hidden inputs called `_csrf` on the same page — the host's and the app's — is a bug
  nobody sees until a form posts the wrong token, and this is what gets out of the way of it.
  The name given is the one `CSRFInput`, `CSRFToken`, the check, the CORS allow-list and the
  test client all use.
- **Dependencies by type: `trilha.Provide` and `trilha.Use`**
  ([#55](https://github.com/emersonjoe/trilha/issues/55)). `trilha.Provide(a, v)` files a
  value under its type in `Setup`, and `trilha.Use[T](b)` reads it back from either the
  `*Ctx` of a handler or the `*App` itself, which is what `Setup` and a test have in hand. A
  type nobody provided panics at the call, naming the type, instead of surfacing later as a
  nil somewhere else. The type is the key, so a seam is declared by writing it:
  `trilha.Provide[Mailer](a, SMTPMailer{...})` files the interface. `Values()` stays for glue
  by name.
- The OpenAPI deduction follows a method on a value, not only a package function: a handler
  that reaches its store through `Use` still publishes the schema of what it answers. The
  index now knows methods and the type parameters of a generic function.

### What changes for you
Nothing breaks. `examples/blog` moved off package variables — `internal/posts` is a
`*posts.Store` created in `Setup`, provided, and read with `Use` in every page and route —
because that is the shape that survives two apps in one process, and the example is what
people copy. If your `Setup` keeps state in package variables and you ever mount a second app
in the same binary, or build a second app in a test, that state is shared; `Provide`/`Use` is
the fix, and both apps then get their own.

## 0.33.0 — 2026-09-06

### Added

- `bench/agent`: the ruler of Fase 5. `make bench-agent` copies `examples/blog` or
  `examples/sso` into a module of its own, runs a coding agent (`claude -p`) on four fixed
  tasks — an API route with `Bind`, a page with a `ui` form, switching the login provider to
  Cognito, paginating the post list — and records tokens in and out, turns, denied tool
  calls, time and cost, then decides pass/fail with a hidden test. Three runs per scenario,
  median in `bench/agent/RESULTS.md`; `make bench-agent-dry` proves every hidden test fails
  on the untouched fixture without spending a token. Trilha before × Trilha after, never
  against another framework (#45).
- Reference → Performance: section "Cost per feature for an agent", both locales.
- First measurement in `bench/agent/results.json` (Claude Code 2.1.212, Opus 4.8, 12/12 runs
  green). Median turns and wall time: `comments` 39 / 421 s, `contact-form` 30 / 185 s,
  `cognito` 18 / 73 s, `pagination` 16 / 101 s. This is the "before" every Fase 5 item is
  measured against.
## 0.32.0 — 2026-09-06

### Added
- **The generated file takes the package the folder declares**
  ([#51](https://github.com/emersonjoe/trilha/issues/51)). An app no longer has to be
  `package main`: if the directory being generated already declares `package crm`,
  `trilha gen` writes `trilha_gen.go` into that package and exports
  `func NewApp() *trilha.App` instead of a `main` nobody asked for. The binary that already
  exists mounts it in one line — `mux.Handle("/", crm.NewApp().Handler())` — and there is no
  hand-written registration file to grow silently, because `gen --check` keeps catching the
  folder someone added without generating. `--package <name>` forces the package for a first
  run; after that the existing file remembers it. `trilha dev` and `trilha build` refuse a
  package other than `main` and say why: the host binary is what runs.
- **Middleware for a single method**
  ([#56](https://github.com/emersonjoe/trilha/issues/56)). Besides `Middleware`,
  `middleware.go` may now export `MiddlewareGET`, `MiddlewarePOST`, `MiddlewarePUT`,
  `MiddlewarePATCH` and `MiddlewareDELETE`. They are inherited down the subtree exactly like
  `Middleware`, and the chain of a request is `Middleware` first, then the one for its
  method, both outermost first — so the rule that guards a write stops living inside the
  handler as an `if` next to the business logic, and a mixed page/API route stops paying for
  it on reads. A method middleware that no route in the subtree serves is an error,
  `E_UNUSED_METHOD_MIDDLEWARE`: a rule that guards nothing is worse than no rule. The route
  inspector in `trilha dev` lists the per-method chains next to the route-wide ones.

### Fixed
- **`app/error.go` answers every status, not only 500**
  ([#53](https://github.com/emersonjoe/trilha/issues/53)). A 403, a 401, a 409 or a 422 that
  reaches the framework now renders the app's own error page at its own status, wrapped by
  the root layout, instead of the framework's plain page; 404 keeps going to `not_found.go`,
  and an API route keeps answering `problem+json`. `trilha.StatusOf(err)` is exported for
  the `switch` that page needs, since the page receives the error and not the code. The
  internal page stays as the net underneath: with no `error.go`, or with one that fails, the
  status is still the right one.

## 0.31.0 — 2026-09-06

### Added
- **`auth.Clerk(frontendAPI, clientID, clientSecret, redirectURL)`**
  ([#41](https://github.com/emersonjoe/trilha/issues/41)), the last of the provider
  shortcuts. It takes the Frontend API URL from the dashboard —
  `verb-noun-00.clerk.accounts.dev` in development, `clerk.your-domain.com` in production,
  with or without the scheme and the trailing slash — and produces the one issuer Clerk's
  discovery document declares, which is where people get it wrong.
- The shortcut is deliberately half of what the other three are, because that is all Clerk
  offers, and it says so instead of pretending parity: Clerk's `id_token` carries the
  organization (`org_id`) and no role, so roles fall back to the generic `roles`/`groups`
  pair and a configured claim goes in `Options.RoleClaims`; and Clerk publishes no
  `end_session_endpoint` (backchannel and frontchannel logout are both off), so `Logout`
  clears the local session and writes in the log that the Clerk session was left open.
- The three questions that had kept this open were answered against a real discovery
  document rather than the documentation, and the answers are recorded on the issue:
  discovery exists and is complete, the issuer has no trailing slash, and there is neither a
  role claim nor an end-session endpoint.
- `examples/sso` accepts `SSO_PROVIDER=clerk` with `SSO_FRONTEND_API`; `trilha audit` now
  looks for a hard-coded secret in `auth.Clerk` too, which it did not do for a constructor
  it did not know. The authentication chapter and the `auth` reference cover Clerk in both
  languages, and the role table in the chapter — which had been missing Cognito since
  0.11.0 — lists every shortcut.

## 0.30.0 — 2026-09-06

### Added
- **`Pagination` and `Tooltip` in the `ui` kit**
  ([#39](https://github.com/emersonjoe/trilha/issues/39)). `ui.Pagination(ui.Pages{...})`
  renders page navigation as real links, so a page can be shared, reloaded and indexed: the
  current page is a `<span>` with `aria-current` instead of a link to where the visitor
  already is, the first page has no *previous* (nothing is rendered rather than a disabled
  link), and a window of seven slots always keeps the first and the last page with an
  ellipsis over each gap, so the footer does not grow with the table. A list with one page
  renders nothing. The `Prev`, `Next` and `Label` fields carry the user-visible text, so the
  kit does not have to pick a language.
- `ui.Tooltip(text, ...)` attaches a hint to what it wraps. The text goes into `title`, which
  is the browser's own tooltip and works with `ui.js` off; with the script on the page the
  `title` is removed — two tooltips is worse than none — a bubble with `role="tooltip"` takes
  its place, the target gets `aria-describedby`, and the hint answers to hover, keyboard
  focus and touch, closing with Escape (WCAG 1.4.13). The bubble is clamped to the viewport,
  and its text is written with `textContent`, never `innerHTML`.
- The kit chapter and the `ui` reference cover both in the two languages, with a live demo
  (`ui-paginacao`); `ui.hydrate(el)` now also arms the tooltips of what was inserted later.

### Changed
- The unminified budget for `ui.js` goes from 10 KB to 12 KB. The tooltip is the first
  component since the kit shipped to need script of its own — a hint that cannot be
  dismissed is not accessible — and `ui.css` stays inside its 25 KB.

## 0.29.0 — 2026-09-06

### Added
- **Cookbook: the nine recipes every app writes**
  ([#38](https://github.com/emersonjoe/trilha/issues/38)). A third top-level section of the
  site, next to Learn and Reference, for the question that shows up on the second day: how do
  I open a database, keep someone logged in, receive a file, paginate a list, send an e-mail,
  run a task every hour, put the whole thing in a container? Each page answers one of those
  with the trade-offs written down — the pool sized once per process and closed on shutdown,
  the session that costs one indexed query and can be revoked now, the upload served from a
  sandboxed mount, offset pagination and the cursor that replaces it, the mailer behind an
  interface so a test sends nothing, the ticker that stops with the app, the distroless image
  and the two probes.
  Two more pages close the set: a **production checklist** read from top to bottom before the
  first deploy (what `trilha audit` finds for you, what it cannot see, and the two things to
  prepare for the bad day) and a **migration guide** — plain `net/http` to Trilha one route at
  a time, with both systems in the same process, plus what to run when moving between minor
  versions.
  Every Go block on those pages is copied from `examples/cookbook`, which is part of the
  repository's module: `go vet ./...` compiles it and a site test checks that each block still
  appears, character for character, in the file it came from. A recipe that stops compiling
  breaks the build before it can mislead anyone.

## 0.28.0 — 2026-09-06

### Added
- **Route inspector in `trilha dev`**
  ([#37](https://github.com/emersonjoe/trilha/issues/37)). While the dev server runs,
  `/_trilha/routes` shows the map of the app: every route in the order the router decides,
  with kind, methods, source folder, the layouts that wrap it (outermost first) and the
  middlewares that run before it. A box at the top answers "who serves this path?" — the
  pattern that wins and the value of each parameter, resolved by an `http.ServeMux` built from
  your own patterns rather than by a second implementation of the precedence rules.
  The page is served by the dev supervisor, not by the app: it is not in the binary
  `trilha build` produces, and the same URL in production is a 404 like any other.

## 0.27.0 — 2026-09-06

### Added
- **`trilha generate page|route|component`**
  ([#36](https://github.com/emersonjoe/trilha/issues/36)). The command takes the URL and writes
  the folder the convention asks for: `trilha generate page /blog/{slug}` creates
  `app/blog/slug_/page.go` with `c.Param("slug")` already read, `trilha generate route
  /api/itens/{id}` creates `app/api/itens/id_/route.go`, and `trilha generate component Aviso`
  creates `internal/components/aviso.go` (`--dir` for another folder). What comes out compiles,
  and `trilha_gen.go` is regenerated at the end, so the URL answers before the editor is open.
  The package name is the one already declared in the folder when there is one, otherwise it
  is derived from the folder (`slug_` → `slug`, `relatorio.csv` → `relatoriocsv`, `type` →
  `type_`). An existing file needs `--force`; page and route in the same folder is refused
  with or without it, because that is a convention, not a preference.

## 0.26.0 — 2026-09-06

### Added
- **A written public API, and a test that guards it**
  ([#35](https://github.com/emersonjoe/trilha/issues/35)). `API.md` (and
  `docs/pt-BR/API.md`) says which packages the stability promise covers — `trilha`, `h`, `ui`,
  `tmpl`, `ai`, `ai/mcp`, `auth`, `cache` — and what it does not: `internal/`, the exact output
  of the CLI, the HTML the `ui` components emit, the generated `trilha_gen.go`. It also says
  what counts as a breaking change, and the cycle a symbol goes through before it disappears:
  a `Deprecated:` note naming the replacement, a line in this file, and at least one minor
  version of coexistence.
- **`api/current.txt`**: the exported surface of those eight packages, one line per symbol, in
  the format of Go's own `api/go1.txt` — no parameter names, no documentation, sorted.
  `TestSuperficiePublica` compares it on every `make test` and fails listing what came in and
  what went out; `make api` rewrites it after an intentional change, and the diff of that file
  is what makes a removal visible in review instead of in someone else's build. A symbol
  carrying `Deprecated:` shows up marked. A second test refuses a public package that nobody
  added to the list.
- `GOVERNANCE.md`, the reference overview on the site and `CONTRIBUTING.md` point at the
  document, in both languages; the constitution's principle IV now carries the boundary and the
  deprecation cycle (version 1.4.0).


## 0.25.0 — 2026-09-06

### Added
- **A written threat model** ([#34](https://github.com/emersonjoe/trilha/issues/34)).
  `SECURITY-MODEL.md` (and `docs/pt-BR/SECURITY-MODEL.md`) lists the assets, the trust
  boundaries, the actors and the threats by STRIDE, each pointing at the control that answers
  it — and, just as importantly, at what stays **open**: domain authorization, secrets at
  rest, an audit trail of business actions, volumetric attacks. Linked from `SECURITY.md` and
  from the security chapter.
- **`Config.AllowedHosts`**: a request whose `Host` is not in the list is answered with 400
  before the router, the probes and CORS, which is what keeps a forged `Host` out of the
  absolute URLs your app builds (password-reset links, invitation e-mails) and out of any
  cache in front. The port and the case do not count; `*.example.com` allows one extra label;
  `localhost` and the loopback addresses always pass in `Dev`. `TRILHA_ALLOWED_HOSTS=a,b`
  fills it from the environment. **An empty list keeps today's behaviour.**
- **A `host` security event** on every refusal, in the log, in
  `trilha_security_events_total` and in `Config.OnSecurityEvent`.
- **`trilha audit`** warns when the app declares no `AllowedHosts`.

## 0.24.0 — 2026-09-06

### Added
- **`-race` and fuzzing in CI** ([#33](https://github.com/emersonjoe/trilha/issues/33)). Two
  new jobs run on every push: `go test -race ./...` and 20 seconds on each fuzz target. A
  concurrency test (`TestConcorrencia`) hits one app from 32 goroutines — login, signed page,
  API route, static file, `/metrics` — so the detector has real contention to look at instead
  of a suite that answers one request at a time.
- **Six fuzz targets, one invariant each**: `FuzzRouteMatch` (no target crashes the app or
  serves a file from outside `public/`), `FuzzBindForm` and `FuzzBindJSON` (no error implies
  every `validate` rule holds), `FuzzSignedVerify` (a cookie is only accepted if some key
  would have produced it, and only until it expires), `FuzzParseTraceparent` (the trace id is
  empty or hex that came from the header) and `FuzzRenderEscapes` (what goes into `h.Text` or
  an attribute comes back escaped).
- **`make race`, `make fuzz` and `make fuzz-long`**, with `scripts/fuzz.sh` running the list
  of targets — `go test -fuzz` takes one target of one package at a time. `FUZZTIME=2m make
  fuzz` for a longer round; a failure lands in `testdata/fuzz/<Target>/` and gets committed
  with the fix, so `go test ./...` replays it forever.
- **A "Race and fuzzing" section in the Testing chapter** and the new commands in
  `CONTRIBUTING.md`, in both languages.

## 0.23.0 — 2026-09-06

### Added
- **Test helpers in `package trilha`: the client every app was writing by hand**
  ([#32](https://github.com/emersonjoe/trilha/issues/32)). `trilha.TestRequest(t, app, method,
  target, opts...)` sends one request through the real path — mux, middlewares, layouts, CSRF,
  error negotiation — and returns a `*TestResponse` with chainable assertions
  (`WantStatus`, `WantContains`, `WantHeader`, `JSON(&v)`, `Cookie(name)`). No assertion returns
  an `error`: a failure stops the test printing the target, the status and the body.
- `trilha.NewTestClient(t, app)` keeps the cookies the app sets, so a flow (open the form,
  submit it, read the result) is three lines with `Get`, `PostForm` and `PostJSON`.
- Every request carries the CSRF cookie and, on a method with a body, the matching
  `X-CSRF-Token` header. It is not a hole: cookie and token come from the same client, which is
  what double submit asks a browser for. `WithoutCSRF()` is how a test proves the refusal.
- `trilha.TestRoute(t, route, method, target)` exercises one `route.go` with its middlewares
  and resolves `{id}` from the pattern; `trilha.TestPage(t, route, target)` renders a page with
  its layouts and hands back the node in `res.Node`, so an assertion survives a change of
  layout. Both mount a throwaway app in `Dev`; `WithApp(a)` uses yours.
- Options: `WithApp`, `WithHeader`, `WithCookie`, `WithSigned` (a cookie signed by the app's own
  signer, so the admin page needs no `POST /login` first), `WithForm`, `WithJSON`, `WithBody`
  and `WithoutCSRF`.
- `TestingT` is the interface the helpers take (`Helper`, `Fatalf`), so `package trilha` still
  never imports `testing`: the test flags stay out of the production binary. `TestResponse`
  embeds `*httptest.ResponseRecorder`, so `Code`, `Body` and `Header()` remain at hand.
- New chapter [Testing](https://trilha.dev/learn/testing) (`/pt/aprender/testes`) and the
  helper table in `reference/app`.

### Changed
- The five examples use the helpers: `examples/blog`, `examples/cadastro`,
  `examples/orcamento`, `examples/sso` and `examples/assistente` no longer carry their own
  `httptest` client, cookie jar or CSRF copy — 500 lines became 254.

## 0.22.0 — 2026-09-05

### Added
- **`trilha openapi`: the OpenAPI 3.1 document of the API routes, deduced from the code**
  ([#31](https://github.com/emersonjoe/trilha/issues/31)). No annotation to keep in sync: the
  folder gives the path and the path parameters, the exported `GET`/`POST`/`PUT`/`PATCH`/
  `DELETE` give the operations, the doc comment gives `summary` and `description`,
  `c.Bind`/`c.BindJSON` give the request body and a 422, `c.JSON(status, v)` gives the
  response with the schema of `v`, `WriteHeader` gives a bare status, `c.Header("Content-Type", …)`
  gives the media type, and `trilha.ErrNotFound`, `trilha.Errorf` and `&trilha.Problem{Status: …}`
  give the `problem+json` responses. Page routes are not described.
- The schema of a struct comes from the same `json` and `validate` tags `Bind` reads, so the
  document cannot promise what the validation refuses: `required`, `maxLength`, `enum`,
  `format` (`email`, `url`, `date-time`) and the numeric bounds. Every operation carries the
  `default` response with the `Problem` schema, the shape of every API error since 0.21.0.
- `openapi:` directives for what reading the handler cannot tell — a middleware, a `c.Query`,
  a response built elsewhere: `openapi:response <status> [type]`, `openapi:body <type>`,
  `openapi:query <name> <type> [description]` and `openapi:tag <name>`. A type nobody declares
  is an error naming the file and the handler, not an empty schema.
- `trilha openapi --check` compares the document with the file on disk and exits `1` when they
  differ, the way `gen --check` does; `-o -` writes to stdout; `--title`, `--version` and
  `--server` fill what the code cannot know.
- `examples/orcamento` declares its `mes` parameter and its tag; `examples/blog` declares the
  429 its rate-limit middleware answers.

## 0.21.0 — 2026-09-05

### Changed
- **API errors are now [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457) problem details**
  ([#30](https://github.com/emersonjoe/trilha/issues/30)), sent as
  `application/problem+json`. The mapping from the old body: `error` → `title`, `status`
  stays, `fields` stays; `type`, `instance` and `request_id` are new. A client that reads
  `fields` needs no change; one that reads `error` reads `title` instead.
- **The format of an error is negotiated with `Accept`, not guessed from the path.** A
  `KindAuto` route from `route.go` answers `problem+json` unless the client prefers
  `text/html` (ranked by `q`), wherever the route lives — the `/api/` prefix no longer
  forces JSON on a browser, and an API outside `/api/` no longer sends a page to a JSON
  client. `KindAPI` and `KindPage` still do not negotiate. For a request that matches no
  route, `Accept` decides and the `/api/` prefix is the last resort.

### Added
- `trilha.Problem`: `Type`, `Title`, `Status`, `Detail`, `Instance`, `Fields` and `Extra`
  (extension members, written at the top level). Return one from a handler to describe an
  error the client can act on; the framework fills in what is missing.
- `trilha.ProblemType func(status int) string`, for an app that documents its errors at
  URLs of its own, and `trilha.ProblemMediaType`.
- `c.Accepts(offers ...string) string`: content negotiation with `q` values, `type/*` and
  `*/*`. An absent or `*/*` `Accept` picks the first offer.
- `examples/blog` answers 409 with its own `type` and a `slug` extension member when a title
  repeats.

### Notes
- A 5xx never carries a `Detail` the framework derived, in production: the message goes to
  the log with the `request_id` (ASVS V7.4.1). In `Dev` it comes in the response. A `Detail`
  written by the handler is always sent.
- `request_id` travels in the body as well as in `X-Request-ID`, because a script from
  another origin cannot read the header without `Expose-Headers`.

## 0.20.0 — 2026-09-05

### Added
- `Config.CORS` ([#29](https://github.com/emersonjoe/trilha/issues/29)): the cross-origin
  policy of the app in one place — `Origins` (exact, or the single entry `"*"`), `Methods`,
  `Headers`, `Expose`, `Credentials` and `MaxAge`. The zero value is off: no header is added
  and `OPTIONS` keeps reaching the router.
- The `OPTIONS` preflight is answered by the framework, before the router, so it works on
  every route and on static files: 204 with `Allow-Origin`, `Allow-Methods`, `Allow-Headers`
  and `Max-Age` for an allowed origin and method, 403 otherwise.
- `examples/blog` opens `/api` to one origin, with the preflight covered by an integration
  test.

### Notes
- An unsafe or malformed policy panics in `New`, not on the first request from outside:
  `"*"` together with `Credentials`, `"*"` mixed with other origins, and an origin with a
  path, a trailing slash or no scheme.
- `Vary: Origin` goes out with every response that carries an `Origin`, so a shared cache
  never serves the allowed origin's response to somebody else.
- A **simple** request from an unlisted origin is served as usual, only without the CORS
  headers: the browser is what hides the response from the script. Only the preflight is
  refused with a status.

## 0.19.0 — 2026-09-05

### Added
- `c.File(field, trilha.FileRules{...})` ([#28](https://github.com/emersonjoe/trilha/issues/28)):
  one file from a multipart form, answered only after the three checks an upload needs.
  `MaxSize` is a limit per file, apart from `Config.MaxBodyBytes`; `Accept` is matched
  against the media type detected in the first 512 bytes of the content, never the extension
  and never what the client announced; `Optional` says whether an absent field is an error.
- `trilha.Upload`: `Name` sanitised (no directory, no separator of either platform, no
  control character, at most 100 characters, never empty or `..`), `MIME` and `Ext` from the
  content, `Size`, and `File` positioned at the start. `up.Save(dir)` writes inside `dir`
  with mode 0600 under a free name (`note.pdf`, then `note-1.pdf`), so a second upload never
  overwrites the first, and the name cannot walk out of `dir`.
- Two messages in `ValidationMessages`, `filemax` and `filetype`, translated by
  `UseValidationPTBR` like the others.
- `examples/blog` now receives the attachment through `c.File`, showing the message in the
  form (422) instead of answering 500.

### Notes
- A rule that fails is `FieldErrors` under the field's name — the same answer `Bind` gives,
  so the same 422 form flow works for uploads.
- Type detection is `http.DetectContentType`: formats that are a zip inside (`.docx`,
  `.xlsx`) come back as `application/zip` and a CSV as `text/plain`. Where the difference
  matters, the app looks at the content itself.

## 0.18.0 — 2026-09-05

### Added
- Declarative validation in `Bind` ([#27](https://github.com/emersonjoe/trilha/issues/27)):
  the `validate:"required,min=3"` tag next to the field, applied right after the values are
  converted, in the same pass. Rules: `required`, `min`, `max`, `len`, `email`, `url`,
  `oneof` and `eqfield`, each meaning what it should per type (characters for text, value
  for numbers, date for `time.Time`, items chosen for `[]string`). The answer is still
  `FieldErrors`, with every message at once.
- `trilha.Validator` (`interface{ Validate() error }`): a field type checks itself, and a
  struct's own `Validate` runs at the end, only when no field failed — which is what makes a
  check that reads two fields safe. Value and pointer receivers both work.
- `trilha.AddRule(name, func(trilha.Field) bool)` registers a rule for the tag;
  `trilha.Field` carries `Name`, `Param`, `Text`, `Value` and `Other(name)` for a rule that
  compares two fields. A name that already exists panics, and so does an unknown name in a
  tag: a typo would otherwise be a form that accepts anything in production.
- `trilha.ValidationMessages` (message per rule, with `{param}`) and
  `trilha.UseValidationPTBR()`, which also switches `BindInvalid`. Messages are read by the
  person filling the form, which is why they are the one part of the runtime that ships
  translated.
- `BindJSON` validates too, naming the field by its `json` tag so the message comes back
  under a key the client recognises.

### Notes
- `required` means "not the zero value". Where `0` or `false` is a real answer, declare the
  field as a pointer: a `*int` that arrived holding `0` is present.
- Every rule but `required` ignores an empty value, and a value that does not convert gets
  `BindInvalid` and no rule message — one message per field.
- Nothing changed for a struct without `validate` tags.

## 0.17.0 — 2026-09-05

### Added
- HTTP cache on the `Ctx` ([#26](https://github.com/emersonjoe/trilha/issues/26)):
  `c.ETag(tag)`, `c.LastModified(t)` and `c.CacheControl(v)`. The two first write their
  header and report whether the request already had that version; `true` means the `304`
  is written, so the handler returns `nil, nil` and the body never travels. Only `GET` and
  `HEAD` answer `304`; `If-None-Match` accepts a list, `*` and weak tags (RFC 9110
  §8.8.3.2), and when both are declared it is the one that decides, with the date left as
  metadata.
- Files under `static/` now carry an `ETag`: the same content fingerprint that goes in the
  `?v=` of the URL, so a second visit costs a `304` and no bytes. Two deploys of the same
  file keep the same tag.
- The post page in `examples/blog` revalidates with the post's date, alongside
  `Cache-Control: private, no-cache`.

### Notes
- Trilha does not compute an ETag from the rendered body: every response carries a fresh
  CSP nonce, so such a tag would never match twice. The version is the data's, and the
  handler is the one that knows it.

## 0.16.0 — 2026-09-05

### Added
- `cache` package ([#25](https://github.com/emersonjoe/trilha/issues/25)): an in-memory
  cache with expiry, tags and bulk invalidation. `cache.New(cache.Options{Name, MaxEntries,
  Metrics})` is created by the app, not by the framework, and the ceiling is mandatory
  (default 10 000, LRU eviction) — a cache without one is a memory leak that takes a week
  to show up. `Set`/`Get`/`Delete`/`Invalidate`/`Clear`/`Len`/`Stats` are the untyped half;
  `cache.Get[T]`, `cache.Do[T]` and `cache.Once[T]` are the typed half, because Go does not
  allow type parameters on methods.
- `cache.Do(ctx, c, key, fn)` returns the cached value or produces it with `fn`, with one
  flight per name: whoever arrives during a fetch waits for it instead of piling onto the
  database, which is what the first request after an `Invalidate` would otherwise do. An
  error is returned to everyone waiting and cached for nobody, and the cache lock is not
  held while `fn` runs, so a nested `Do` works.
- `cache.Once(c, name, fn)` answers a question once per request and forgets it with the
  response — for what a layout, a page and three components all need to know. It is not the
  cache, and cannot outlive the request the way a per-user value in a shared cache would.
- Four metric series with `Options.Metrics`, labelled by the cache's name:
  `trilha_cache_hits_total`, `trilha_cache_misses_total`, `trilha_cache_evictions_total`
  and `trilha_cache_entries`.

### Changed
- The HELP text of the five framework metrics is now in English, like the rest of the code.
  The series names are untouched, so no dashboard or alert changes.

## 0.15.0 — 2026-09-05

### Added
- `Ctx.Hijack()`, `Ctx.AllowBody(n)` and `Ctx.NoReadDeadline()`
  ([#24](https://github.com/emersonjoe/trilha/issues/24)): the two things a long connection
  and a large body were missing. Trilha's response now implements `http.Hijacker` (libraries
  type-assert on it), and `Hijack` clears the deadlines a hijacked connection would otherwise
  inherit from the server, marks the request as hijacked so the framework writes nothing more
  on it, and logs 101. `AllowBody` replaces `Config.MaxBodyBytes` for one request — call it
  from the route's `middleware.go`, since form CSRF reads the body before the handler runs —
  and going over the new limit is still a 413.
- `ui.UploadTo(id)`, `ui.UploadBar()` and `ui.UploadScript(c)`: a file upload with a progress
  bar, off until a form asks for it. The form is an ordinary
  `multipart/form-data` form with a CSRF field; with JavaScript on, the kit sends it with
  XHR, fills the `<progress>` from the browser's own progress event, fires `trilha:upload`,
  and swaps the answer in through `Trilha-Fragment` — so the same handler answers the piece
  or the whole page. A 5xx, a network error or a piece without the id submits the form for
  real. The behavior ships as a separate `public/ui.upload.js` that `ui.Head` does not load.

### Changed
- `ui.Files` now lists five names; `trilha ui --js-only` writes all three `.js` files.

### Notes
- **WebSocket stays out of core, and that is the decision.** The protocol is transport: it
  touches no route, no layout and no render, while fragmentation, control frames, the close
  handshake, UTF-8 validation, masking, backpressure and `permessage-deflate` are a few
  hundred lines the Autobahn suite tests in 500+ cases. Your app can add `coder/websocket` to
  its own go.mod — principle II binds the framework, not the app — but it cannot take those
  lines out of the framework. `Hijack` is the door, and a real handshake is covered end to
  end in `hijack_test.go`.

## 0.14.0 — 2026-09-05

### Added
- `ui.Navigate(id)`, `ui.NoNavigate()` and `ui.NavigateScript(c)`
  ([#23](https://github.com/emersonjoe/trilha/issues/23)): client navigation, off until a
  region asks for it. A click on a same-origin link inside a marked region fetches the next
  page and replaces one element of the current one, so the header, the sidebar and the
  scroll position around it do not blink. Nothing moves to the client: the address in the
  bar is the one a normal navigation would use, the route answers the same whole document,
  and without JavaScript the link is a link. Back and Forward work and restore the scroll
  position of the entry they return to; `Cmd`-click, `target`, `download` and links to
  another origin are untouched; the region gets `aria-busy` while it waits, focus moves to
  what came in, and `trilha:swap` fires, which is how an island on the new page mounts. One
  request at a time — a second click aborts the first — and a 5xx, a network error, a
  redirect or a page without that id gives up and navigates for real. The behavior ships as
  a separate `public/ui.nav.js` that `ui.Head` does not load, so an app that does not
  navigate this way downloads nothing for it.

### Changed
- `ui.Files` now lists four names and `trilha ui --js-only` writes both `.js` files.

## 0.13.0 — 2026-09-05

### Added
- `Ctx.Island(src, props, children...)`
  ([#22](https://github.com/emersonjoe/trilha/issues/22)): an interactive region inside a
  page that stays static. The server renders the children as the fallback and the browser
  loads one ES module from `public/`, whose default export is the mount function, called with
  the element and the props. The props travel as an escaped attribute and come back through
  `JSON.parse`, so a value from the database is data and never markup; props that do not
  serialize warn once and leave the fallback alone. No bundler, no global hydration: the
  module is addressed through `Asset` (content hash in the URL), only the islands on the page
  are mounted, each once, and the loader is a single inline script carrying the request nonce
  — which is what lets the default CSP accept it without `unsafe-inline`. An island that
  arrives inside a fragment mounts too: the loader listens for `trilha:swap`.

## 0.12.0 — 2026-09-05

The five oldest open issues, all from the same place: an app already running on Trilha
(Partiu, 76 routes) reporting what hurts *after* adoption.

### Added
- `func Config(cfg *trilha.Config) error` is now an accepted form in `app/setup.go`
  ([#15](https://github.com/emersonjoe/trilha/issues/15)): reading the app's own
  configuration is the operation that most often fails on boot, and it can finally fail
  where it happens — the generated file stops the boot with your message. The form without a
  return keeps working, like `Setup` (with error) and `Layout` (without) already did.
- `Config.Mounts map[string]fs.FS` ([#17](https://github.com/emersonjoe/trilha/issues/17)):
  static trees served at URL prefixes, tried before `Public`, longest prefix first, falling
  through when the file is not there. An app that already exists almost never has its disk
  tree shaped like its URL tree, and the two ways out were reorganizing the disk to please
  the router or writing an overlay `fs.FS` by hand.
- `Config.LogRequest func(c *Ctx, status int, dur time.Duration) bool`
  ([#16](https://github.com/emersonjoe/trilha/issues/16)): decides per request, with the
  response already written, what enters the access log. In the reported measurement, 74% of
  the lines were static files answered with 200. It also covers "do not log the health
  check" and "sample 1% of the traffic".
- `trilha gen --check` ([#18](https://github.com/emersonjoe/trilha/issues/18)): generates in
  memory, compares with the committed file and exits 1 showing the differing lines — one
  line in the CI, and a folder added to `app/` without `trilha gen` stops being a 404 nobody
  can explain. The generated file now also carries `//go:generate trilha gen`, and
  `trilha audit` warns when the CLI version differs from the library's in `go.mod`.

### Changed
- The missing-`TRILHA_SECRET` warning moved from every boot to the moment a cookie is
  actually signed ([#19](https://github.com/emersonjoe/trilha/issues/19)), once per cookie
  and naming it and the route. An app with its own session never signs one, and a WARN that
  appears always and never means anything is what teaches a team to stop reading WARN.
- `Asset` fingerprints files in `Mounts` too, and the `name` given to `StaticHeaders` is now
  the URL name, which is what tells one mount from another.

### Fixed
- `trilha audit` never checked calls to `auth.Cognito(...)`: 0.11.0 taught `secretArg` where
  the secret sits but the scan still looked only for `OIDC`, `EntraID` and `Keycloak`, so a
  literal Cognito secret went unreported.

## 0.11.0 — 2026-09-05

### Added
- `auth.Cognito(region, userPoolID, clientID, clientSecret, redirectURL)` (spec 020, part of
  [#41](https://github.com/emersonjoe/trilha/issues/41)): builds the issuer
  `https://cognito-idp.<region>.amazonaws.com/<userPoolID>` and reads roles from
  `cognito:groups`, with no configuration.
- `Provider.LogoutDomain`, for the one thing Amazon Cognito does outside the standard: it
  publishes no `end_session_endpoint`, so ending the session there is `GET /logout` on the
  managed login domain, with `logout_uri` instead of `post_logout_redirect_uri`. Set the
  domain and `Logout` federates; leave it empty and `Logout` clears the local session, logs
  that this is all it did, and does not pretend otherwise. Other providers ignore the field.
- `trilha audit` knows where the client secret sits in `Cognito(...)`, so a literal secret in
  that call is caught like any other.

### Changed
- The authentication chapter and the `auth` reference document the Cognito shortcut in both
  locales, and record why **Clerk** has none: its public documentation describes
  `/.well-known/jwks.json` and an `id_token` with `org_id`, but neither a
  `/.well-known/openid-configuration` — where `auth` reads every endpoint — nor a claim
  carrying the role in the organization. A shortcut built on a guess would be worse than
  none; [#41](https://github.com/emersonjoe/trilha/issues/41) stays open for it.

## 0.10.0 — 2026-09-05

### Added
- Fragments (spec 018, issues #20 and #21): `Ctx.Fragment()` returns the id the client wants
  to swap (the `Trilha-Fragment` header). On a fragment request the same route answers with
  no layouts, no document envelope and no dev server script; every HTML response now carries
  `Vary: Trilha-Fragment`, and a redirect becomes **204 with `Trilha-Location`** so the
  client navigates for real. Middleware, CSRF and status behave as before.
- `ui.Swap(id)` and `ui.NoPush()`: a marked `<a>` or `<form>` swaps element `#id` only, with
  `aria-busy` while it waits, focus on the first `[aria-invalid=true]` on 422, focus and
  caret handed back to the field in use otherwise, hydration of what came in and a
  `trilha:swap` event. On 5xx, a network error or a fragment without the id, the kit gives up
  and navigates or submits normally — with JavaScript off, link and form work as they always
  did. `window.ui.swap` and `window.ui.hydrate` do the swap by hand.
- `examples/cadastro`: a search that filters the list and a form that saves without
  reloading, with tests covering both paths (with and without the header).
- "Interactivity" chapter on the site (`/learn/interactivity`, `/pt/aprender/interatividade`)
  and reference entries for `Ctx.Fragment`, `ui.Swap` and `ui.NoPush`.

## 0.9.0 — 2026-09-05

### Added
- Internationalization (spec 015). Everything public is English by default with a Brazilian
  Portuguese translation:
  - Site: English at `/`, `/learn`, `/reference`; Portuguese at `/pt`, `/pt/aprender`,
    `/pt/referencia`. `<html lang>`, `hreflang` alternates (`en`, `pt-BR`, `x-default`) and a
    language switcher on every page. The old `/aprender/...` and `/referencia/...` URLs answer
    301 to `/pt/...`. A test keeps both locales in sync (same pages, same demos).
  - `README.md` in English + `README.pt-BR.md`; `CONTRIBUTING`, `GOVERNANCE`, `SECURITY`,
    `SUPPORT` and `CODE_OF_CONDUCT` in English with translations in `docs/pt-BR/`; issue and
    PR templates in English.
  - CLI messages in English by default, Portuguese when `TRILHA_LANG` (or `LC_ALL`,
    `LC_MESSAGES`, `LANG`) starts with `pt`. `trilha new --lang en|pt` picks the language of
    the generated texts and `<html lang>`; the default follows the CLI language.
- `App.Export` writes an HTML redirect stub (`meta refresh` + canonical + `noindex`) for
  pages that answer a same-site 3xx, so renamed URLs keep working on static hosts. Redirects
  to another origin or to the page itself are export errors.

### Changed
- Every message from the runtime, scanner, generator, dev server, scaffold, `auth`, health
  and metrics is now in English (they end up in your code, logs and terminal). `trilha.BindInvalid` defaults to
  `"invalid value"`; the export marker file says `generated by trilha export`.
- `scaffold.UIResult.Action` uses the English constants `UICreated`, `UIUpdated`, `UIKept`,
  `UIKeptTheme`, `UIModified`; the CLI translates them for display.
- Constitution 1.2.0: "English by default, Portuguese as a translation" replaces "public
  texts in Portuguese". Specs and the constitution itself stay in Portuguese; the `examples/`
  apps stay in Portuguese and the documentation says so.

## 0.8.0 — 2026-09-05

### Added
- `Ctx.Asset` and `App.Asset` (spec 017): the address of a file in `Config.Public` carries
  the content hash (`/site.css?v=8f3a1c92`), with `BasePath` applied. A request whose
  version matches gets `public, max-age=31536000, immutable`; a wrong or missing version
  keeps the previous behavior, and in `dev` nothing is immutable. The file is read once in
  production; in `dev` a `Stat` decides whether to re-read it. A path that does not exist
  comes back unversioned, with a warning.
- `trilha audit`: warning when `immutable` shows up in a project that does not use `Asset`.

### Changed
- `ui.Head`, the site layout, the examples and `trilha new` now link assets through
  `c.Asset`. This fixes the problem that started the spec: publishing the site left, for up
  to ten minutes, new HTML with old CSS and JS.

## 0.7.0 — 2026-09-05

### Added
- OpenID Connect authentication (spec 016) in the `auth` package, with no external
  dependency: `auth.OIDC`, `auth.EntraID` and `auth.Keycloak`; `Start`/`Callback`/`Logout`
  with PKCE (S256), `state` and `nonce` in 10-minute signed cookies; `id_token` validation
  against the provider's JWKS (RS256/384/512 and ES256/384, `kid` required, one-hour cache
  with key rotation throttled to one fetch per minute); session in a signed cookie with an
  absolute deadline, idle window and a new identifier on every login; optional `Store`
  (`auth.NewMemoryStore`) for immediate revocation; `Require`, `RequireRole`, `Optional` and
  `User`; roles read from each provider's place (`roles`/`groups`/`wids` on Entra ID,
  `realm_access` and `resource_access[client]` on Keycloak) and from `Options.RoleClaims`;
  federated logout when the provider publishes `end_session_endpoint`.
- `examples/sso`: protected area, required role, API answering 401 as JSON and logout, with
  integration tests. Chapter and reference on the site.
- `trilha audit`: client secret written in the code and `redirect_uri` over `http://`
  outside `localhost` (both critical).

## 0.6.0 — 2026-09-05

### Added
- Observability (spec 014): `/_trilha/health/live` and `/_trilha/health/ready` probes with
  `App.Check` (deadline, parallel execution, cache and `application/health+json` response),
  `App.HealthReport`; metrics registry `App.Metrics()` (`Counter`/`Gauge`/`Histogram` with
  labels and a cardinality cap) exposed in the Prometheus text format when
  `Observability.Metrics` is configured; framework metrics (requests, latency, in flight,
  security events, panics, runtime and `trilha_build_info`); `Ctx.TraceID` and `Ctx.Log`
  with `traceparent` propagation (W3C Trace Context); `Config.Observability` with a
  gatekeeper by token (`TRILHA_OBS_TOKEN`, constant-time comparison) or trusted network;
  three new items in `trilha audit`; chapter and reference on the site.

### Changed
- Health details and metrics are closed by default outside `dev`: without a token or a
  trusted network, the metrics endpoint answers 401 and health returns only `status`
  (NIST SP 800-53 AU-9, OWASP API Security 2023 API8).

## 0.5.3 — 2026-09-05

### Fixed
- Site: the "Form with CSRF in one line" demo did not react to submit — the
  `onclick="return false"` on the `<form>` itself cancelled every click inside it (spec 013).
  The submit is now intercepted by `tema.js` and shows the `POST → 303 → GET /eventos/<slug>`
  flow; without JavaScript the form just reloads the page.
- No inline event handlers on the site or in the examples (Trilha's default CSP blocks them):
  a leftover `onchange=""` was removed from the budget example, and a test sweeps every page
  to keep them out.

### Added
- Spec 012 (documented backlog): reduce the fixed per-request cost measured in spec 011 (CSP
  rebuilt on every request, nonce drawn even for API routes, value map always allocated, log
  formatted even when discarded).

## 0.5.2 — 2026-09-05

### Added
- Benchmarks (spec 011): `bench/` module comparing against the standard library (page, JSON,
  static file, 200 routes, middlewares), `make bench`/`make bench-results`,
  `bench/RESULTS.md`, the "Performance and comparison" page on the site and a CI job.

## 0.5.1 — 2026-09-05

### Added
- Statistics (spec 010): cookie-free page counts on the site via GoatCounter, enabled by the
  `SITE_ANALYTICS` variable; `scripts/traffic.sh` and the `traffic` workflow (daily snapshot
  of repository traffic on the `stats` branch, optional through `TRAFFIC_TOKEN`).

## 0.5.0 — 2026-09-05

### Added
- Examples (spec 009): `examples/cadastro` (medium) and `examples/orcamento` (complex), with
  READMEs and tests; "Examples" chapter on the site.
- `c.Bind(&struct)` (form or JSON, nested structs with a prefix), `trilha.FieldErrors` (422
  with `fields` in APIs), `c.Render(code, node)` (page with layouts from a POST); in the kit:
  `ui.Errors`, `ui.InvalidIf`, `ui.SelectOptions`, `ui.Checked`.

## 0.4.0 — 2026-09-05

### Added
- UI kit (spec 006): `ui` package (components, variants, Lucide icons), assets
  `public/ui.theme.css`/`ui.css`/`ui.js` copied by `trilha new` and `trilha ui`, theme
  contract compatible with shadcn/ui v4; `blog` and `assistente` examples restyled; live
  demos on the site. `h`: repeated `class` attributes are merged into one.

## 0.3.0 — 2026-09-05

### Added
- Issues #10–#14 (spec 008): `Config.DevReload` and `TRILHA_DEV_RELOAD=off` disable the
  reload script in dev; `Route.Kind` (`KindAuto`/`KindPage`/`KindAPI`) and
  `var Kind = trilha.KindPage` in `route.go`; `App.OnShutdown`, `Timeouts.Shutdown` and an
  optional `func Shutdown(a *trilha.App) error` in `setup.go`; the generator omits `main()`
  when the package already has one; folders with a dot in the name (`app.css/` → `/app.css`)
  documented and tested.

### Fixed
- `not_found.go`/`error.go`/`page.go` that write the response and return `(nil, nil)` no
  longer get a second document on top (#11).
- A `route.go` route reached by a browser (`Accept: text/html`, outside `/api/`) gets the
  HTML error page instead of JSON (#12).

## 0.2.0 — 2026-09-05

### Added
- Adoption (spec 007, issues #6–#9): optional `func Config(cfg *trilha.Config)` in
  `setup.go`, called before `trilha.New`; derived fields (`Logger`, `Secret`, `RateLimit`,
  `TrustedProxies`) reapplied when serving starts, so changes in `Setup` count;
  `trilha.NoTimeout`; `Config.StaticCacheControl` and `Config.StaticHeaders`;
  `Ctx.SetContext` and `Ctx.SetRequest`.
- AI (spec 005): `ai` package (OpenAI-compatible client with `Chat`/`Stream`, `Tool`/`Typed`,
  `Agent` with `Run`/`RunStream`, handoffs, `AsTool`, `Parallel`, `Chain`) and `ai/mcp` (MCP
  client and server over stdio and Streamable HTTP); `c.Stream()` for Server-Sent Events;
  `examples/assistente`.
- Security (spec 004): `Config.Security` (CSP with a per-request nonce, HSTS,
  Permissions-Policy, COOP), `Config.TrustedProxies` and `c.ClientIP()`, `Config.RateLimit`
  and `trilha.Limit`, signed cookies (`c.SetSigned`/`c.Signed`,
  `TRILHA_SECRET`/`TRILHA_SECRET_PREVIOUS`), `Config.Timeouts`, security events
  (`Config.OnSecurityEvent`), `c.Nonce()`/`trilha.NonceAttr`, `c.NoWriteDeadline()`,
  `a.Config()`, and the `trilha audit` command.
- `trilha export` and `App.Export`: export of static routes to HTML, with `404.html` and a
  copy of `public/`; `App.AddExportPath` for dynamic routes; `Ctx.Base()` and
  `TRILHA_BASE_PATH` for sites under a subpath.
- `trilha.Run(app)`: the generated `main` now calls it (serve or export).
- Documentation site in `site/`, built with Trilha itself and published on GitHub Pages.
- Community files: CONTRIBUTING, CODE_OF_CONDUCT, SECURITY, SUPPORT, GOVERNANCE, issue and
  PR templates, CODEOWNERS, Dependabot.

### Changed
- `X-Forwarded-Proto`/`X-Forwarded-For` are only honored when coming from `TrustedProxies`
  (before, `X-Forwarded-Proto: https` from any origin marked cookies as `Secure`).
- The generated file calls `trilha.Run(newApp())` instead of `ListenAndServe` directly
  (regenerate with `trilha gen`).

## 0.1.0 — 2026-09-05

### Added
- File-based routing in `app/`: `page.go`, `route.go`, `layout.go`, `middleware.go`,
  `not_found.go`, `error.go`, `setup.go`; `name_` segments, `name__` catch-all, `name-`
  groups.
- Runtime: `App`, `Ctx`, errors as values, CSRF, security headers, body limit, embedded
  static files, `slog` logs.
- `h` DSL and `tmpl` adapter for `html/template`.
- CLI: `new`, `gen`, `dev` (proxy + SSE reload, no rebuild for `public/`), `build`, `routes`.
- `examples/blog` and the test suite (unit, golden, integration, e2e).
