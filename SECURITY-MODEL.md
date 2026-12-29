# Threat model

> 🇺🇸 English · [🇧🇷 Português](docs/pt-BR/SECURITY-MODEL.md)

[`SECURITY.md`](SECURITY.md) says how to report a vulnerability and what the framework
guarantees. This document says **what it is defending against**, so an audit can tell an
intentional choice from an oversight — and so the gaps are written down instead of assumed.

It describes the framework, not your app. Everything below is checked against the code in
this repository; a control named here exists and is reachable from `Config` or from a
documented call. What has no control is listed as **open**.

## Assets

| Asset | Why it is worth attacking |
|---|---|
| The visitor's session | It is the identity: taking it is taking the account. |
| Application data | What the handlers read and write, including other people's data. |
| The signing secret (`TRILHA_SECRET`) | With it, an attacker mints any session cookie. |
| Availability of the process | One machine, one binary: exhausting it takes the site down. |
| The build chain | `trilha_gen.go`, the module graph, the CLI: code that runs with full privilege. |
| Static files and uploads | A file served from the app's origin runs in the app's origin. |

## Trust boundaries

```text
   browser ───(1)───► proxy / TLS ───(2)───► trilha process ───(3)───► database, APIs
   (hostile)                                    │      │
                                                │      └───(4)───► disk: public/, uploads
                                                │
   developer ───(5)───► trilha CLI ─────────────┘  (generated code, dependencies)
```

1. **Browser → app.** Everything is chosen by the caller: method, target, headers, cookies,
   body, `Host`, `Origin`. Nothing crossing here is trusted.
2. **Proxy → app.** `X-Forwarded-For` and `X-Forwarded-Proto` are only meaningful if the peer
   really is your proxy. The framework believes them **only** from a CIDR in
   `Config.TrustedProxies`; from anyone else the peer address wins.
3. **App → outside services.** Out of the framework's hands: it neither opens nor pools those
   connections. Your app owns it — with one exception, `Config.Upstreams`, where the
   framework does make the call. There the target is fixed in the configuration and no part
   of the request can move it; the credential injected by `Upstream.Headers` is the
   session's, never the `Authorization` the browser sent; and the response comes back with
   the upstream's own headers. Anything that upstream returns is data from outside this
   trust boundary: it is passed to the client, not interpreted by the app.
4. **App → disk.** `Config.Public` and `Config.Mounts` are an `fs.FS`, which cannot address
   anything above its root; uploads land through `Upload.Save`, which refuses a name that
   would walk out of the directory.
5. **Developer → build.** The CLI generates code that the app compiles. The generated file is
   committed and `trilha audit` warns when it is stale, so a silent generation is visible in
   review.

## Actors

- **Anonymous visitor** — the default caller of every route with no auth middleware.
- **Authenticated person** — has a session; may attack other people's data through the same
  routes.
- **Operator** — deploys, holds the secrets, reads the logs.
- **The proxy in front** — trusted only where `TrustedProxies` says so.
- **Network attacker** — sees and forges requests; assumed to control any header.

## Threats and controls (STRIDE)

Each line names the control and where it is configured. The explanation of each one lives in
the [security reference](https://emersonjoe.github.io/trilha/reference/security); it is not repeated here.

### Spoofing

| Threat | Control |
|---|---|
| Forged session cookie | HMAC-SHA256 with a key of at least 32 bytes, expiry inside the token, verified in constant time (`SetSigned`/`Signed`). |
| Session fixation | A new session identifier on every login (`auth`). |
| Stolen cookie over HTTP | `HttpOnly`, `SameSite=Lax` and `Secure` whenever the request is HTTPS, plus HSTS. |
| Key rotation without logging everyone out | `Config.PreviousSecret` still verifies while the new key signs. |
| Forged identity from the IdP | OIDC with `state`, `nonce`, PKCE `S256` and signature checked against the provider's JWKS (`auth`). |
| Forged client IP | `X-Forwarded-For` honoured only from `TrustedProxies`. |
| **Forged `Host`** (poisoned cache, password-reset link pointing at the attacker) | `Config.AllowedHosts`: a `Host` outside the list gets 400 before the router. **Off by default** — an empty list keeps today's behaviour. The health probe (`/_trilha/health`, `/live`, `/ready`) answers before this check: it never reflects the `Host` back, and an orchestrator addresses it by IP. |

### Tampering

| Threat | Control |
|---|---|
| Cross-site request from another origin | Double-submit CSRF token on every form; a `route.go` request with the browser's cookies and no `Authorization` is checked too (0.156.0), and `Config.CSRFForAPI` extends it to every API request. |
| Another site opening a WebSocket on the visitor's session (CSWSH) | The browser sends the cookie with a handshake from any origin, with no preflight and no CSRF token. `Ctx.Socket` refuses an `Origin` that is neither the app's host nor in `SocketOpts.Origins` with 403 and an `origin` event, before the upgrade. **`Ctx.Hijack` alone checks nothing.** Proof: `socket_test.go` `TestSocketChecksTheOrigin`. |
| Another site calling the MCP server from the visitor's browser | `ai/mcp` refuses with 403, in every protocol revision, an `Origin` that is neither the app's host, nor named by `Config.CORS`, nor in `Server.AllowedOrigins`. DNS rebinding passes that comparison, because `Host` is the attacker's name too: `Config.AllowedHosts` is the control, and it is off until configured. |
| Secret read back from the size of a compressed page (BREACH) | Responses are gzipped (0.157.0), so the CSRF token written into the page is masked with a fresh pad in every response; the cookie's secret never appears in the HTML. Event streams and already-encoded responses are never compressed. |
| Cookie edited by the client | The signature covers value and expiry; any change fails verification. |
| Injected HTML/JS | `h` escapes text and attributes; `tmpl` escapes per context; `h.Raw` is the one explicit way out. |
| Inline script injected into a page | CSP with a per-request nonce; `base-uri`, `form-action` and `frame-ancestors` locked down. |
| Upload that is not what it says | The media type is sniffed from the content, never from the name or the announced type (`FileRules.Accept`). |
| Path traversal, on the way in or out | `fs.FS` for static files; `Upload.Save` refuses a name that escapes the directory, and writes with mode 0600. |
| A download that the browser runs instead of saving | `Attachment` and `Inline` set the type from the content, always send `X-Content-Type-Options: nosniff`, and `Inline` refuses HTML, SVG and XML outright — a document with script served from the app's own origin is stored XSS with extra steps. |
| A secret stored in the clear | `trilha.Seal` encrypts with AES-256-GCM under a key derived from the app's secret (HKDF-SHA256, a different key from the one that signs), with a random nonce and the format version as additional data. `trilha.Secret` is that plus every accidental exit closed: JSON, `String` and `slog` answer a mask, `Reveal()` is the only way to read it, and `driver.Valuer` means what reaches a column is the sealed bytes and never the string underneath. **The key is the app's secret**: this protects a database dump and a backup, not the operator and not anybody holding the environment. |
| A document framed by a page of another origin | Every response carries `X-Frame-Options: DENY` and `frame-ancestors 'none'`. `Inline` — and only `Inline` — relaxes the pair to same-origin on that one response, because a document nobody may frame cannot be shown in place, which is what `Inline` exists for. The relaxation never applies to a page, to a download, or to an app that wrote its own `Security.CSP`. |
| A CDN that starts to run code in the page | `Config.AssetBases` adds its origin to `img-src`, `media-src`, `font-src` and `connect-src` only. Scripts, styles and WebAssembly keep the app's address even under the prefix, so whoever writes in the bucket changes data and not code. |
| A policy widened for one page and left open for the site | `AllowWasm`, `AllowBlobWorkers`, `AllowBlobImages` and `CrossOriginIsolate` change one response; `Config.Workers` names the worker files that get more than the default. Per route because `CSPExtra` would widen every page, the login included. `'wasm-unsafe-eval'` is not `'unsafe-eval'`: a string still never becomes code. Client navigation keeps the document, and so its policy, so a relaxed page is always loaded, and left, for real. Proof: `isolate_test.go` `TestRelaxacaoDaCSPValeSoNaRota`, `uitest` `TestUIRelaxedPolicyStaysOnThePage`. |
| A filename that writes a header of its own | The name of a download goes through the same sanitiser as an upload's, then out as a percent-encoded `filename*` plus a quoted ASCII `filename`: a quote, a separator or a newline in the name cannot add a parameter or a line. |
| A spreadsheet export that runs what a visitor typed | A text cell starting with `=`, `+`, `-`, `@`, tab or CR goes out behind an apostrophe, so Excel and LibreOffice read text and not a formula (`=HYPERLINK` carrying the row elsewhere); `BindCSV` removes it on the way in. |
| A redirect that leaves the site | `Redirect` takes only a path: no scheme, no `//` or `/\`, and no control character anywhere — browsers drop tab, CR and LF before parsing, so `/<tab>/evil.example` would be `//evil.example`. |
| A server-side request aimed at the inside | Webhooks check every address a name resolves to, at registration and at delivery, and again on the IP actually dialed, so a name that resolves elsewhere the second time (DNS rebinding) is refused. `ValidateExternalURL` reads an IPv4 in any spelling the system resolver accepts (`127.1`, `0x7f.0.0.1`, `0177.0.0.1`), IPv4-mapped IPv6 and CGNAT (`100.64.0.0/10`) as private. |
| Another service's headers landing on this app's session | `Pipe` copies a closed list of response headers and never `Set-Cookie`; the same is true of `Config.Upstreams`. |

### Repudiation

| Threat | Control |
|---|---|
| A blocked request leaves no trace | Every block (CSRF, 401/403, 413, 429, `host`, panic) emits a `SecurityEvent`: `slog.Warn`, the `trilha_security_events_total` metric and `Config.OnSecurityEvent`. |
| Logs that cannot be correlated | A request id per request, in the log and in the error body; `traceparent` is honoured when it is well formed. |
| **Business actions are not audited** | **Open.** The framework logs what it blocks, not what your app decides. An audit trail of domain actions is yours to write. |

### Information disclosure

| Threat | Control |
|---|---|
| Stack trace or internal detail in an error | `problem+json` in production carries status, title and request id; the detail of a 5xx only appears in `Dev`. |
| Metrics or health probes read by anyone | `Observability.Token` or `Observability.Trusted`; `trilha audit` fails when `/metrics` is exposed with neither. |
| Another origin reading responses | CORS is off unless configured; `Cross-Origin-Opener-Policy: same-origin` and `Referrer-Policy: strict-origin-when-cross-origin` by default. |
| Directory listing | Static serving refuses directories. |
| **A signed cookie is readable** | **By design.** `SetSigned` signs, it does not encrypt: the value is visible to whoever holds the cookie. Put an identifier in it, not a secret. |
| **The secret in the environment** | **Open.** `TRILHA_SECRET` lives in the process environment; the framework does not integrate with a secret manager. `trilha audit` checks that it exists and is long enough — nothing more. |

### Denial of service

| Threat | Control |
|---|---|
| Slow client holding connections | `Timeouts` (read header 10s, read 30s, write 60s, idle 120s). |
| Huge body | `Config.MaxBodyBytes` (1 MiB by default) answers 413; `MaxHeaderBytes` 64 KiB. |
| Request flood | Token bucket per client IP (`Config.RateLimit`, which covers `Config.Upstreams` too) and `trilha.Limit` for one subtree; 429 with `Retry-After`. The client IP behind a trusted proxy is the right-most untrusted entry across every `X-Forwarded-For` line. |
| Long connections piling up, or one flooding the server | `SocketOpts.MaxPerKey` caps them per person (429), `Socket.Allow` limits the messages, a room's queues are bounded in both directions and a slow member never holds the others. The size of a message is the library's (`SetReadLimit`). Without a `Key` there is no cap per person. |
| Uploads filling the disk | A multipart file over `MaxFormMemory` spills to a temporary file, and the runtime removes it when the request ends (net/http removes only those of the request it handed out). |
| A handler that panics takes the process down | Recovered at the edge, counted in `trilha_panics_total`, answered as 500. |
| **Volumetric attack, or one that costs the app more than it costs the attacker** | **Open, and out of scope.** A single process cannot absorb it: that belongs to the network in front (CDN, WAF, provider limits). |

### Elevation of privilege

| Threat | Control |
|---|---|
| Reaching a route without a session | `auth` middleware over the subtree; `HasRole` for role checks. |
| A connection that outlives its session | `SocketOpts.Check` is asked while the connection is open and an error ends it with 1008. **Off by default**: without it, a socket opened with a valid session stays until somebody closes it. |
| A logout that does not log out | `Store` (e.g. `MemoryStore`) revokes immediately; without one the cookie is stateless and valid until it expires. |
| Dependency with a known vulnerability | Zero external dependencies in the runtime and the CLI, enforced by a test; `govulncheck` on every CI run. |
| A bug in the parsing of third-party input | `go test -race` and six fuzz targets in CI (route matching, `Bind`, signed cookies, `traceparent`, escaping). |
| **Authorization inside the domain** | **Open, by design.** "Can this person read this invoice?" depends on your data model. The framework gives you the identity and the roles; the decision is yours. |

## Session without a provider

`auth.Sessions` puts the credential inside the app instead of at an identity provider, and
that moves three things in this model:

- **The password hash is now an asset of this app.** `auth.CheckPBKDF2` reads and
  `auth.HashPBKDF2` writes `pbkdf2_sha256$iterations$salt$hash`; the comparison is
  constant-time, and a hash the function cannot parse is a false, never a panic. The
  iteration count travels inside each hash, so raising the default locks nobody out.
- **The login is a guessing oracle unless it is limited.** With OIDC the provider absorbs
  that; here it is `Config.RateLimit`, and `trilha audit` says so when a `Login` has none.
  Answer the same message for a wrong e-mail and a wrong password, and take the same time.
- **`User.Extra` travels with the session** — in the signed cookie, or in the `Store`. It is
  for a token an upstream needs, a tenant, a plan: never for a password, and never for more
  than a cookie should carry.

Revocation is the `Store`'s job, as with OIDC: without one, a session lives in the cookie
until it expires and `Logout` only stops that browser from sending it.

## OWASP Top 10:2025, control by control

The list is the final 2025 edition ([owasp.org/Top10/2025](https://owasp.org/Top10/2025/)).
"Proof" is a file or test that exercises the control; a row with no control says so. This
is a map of the framework, not a claim that an app built with it is free of the class: the
last column of each row is what stays with you.

| Item | Control in the framework | Proof | Not covered by the framework |
|---|---|---|---|
| A01 Broken Access Control | `auth` middleware per subtree, `HasRole`/`RequireRole`, `auth.Policy` (denies what it does not know), CSRF on forms and on browser-credentialed `route.go` requests, `ValidateExternalURL` for server-side requests; the middleware chain is attached to the route and no request header skips it | `auth/auth_test.go` `TestRequireRole`, `auth/policy_test.go` `TestPolicyDeniesWhatItDoesNotKnow`, `island_web_test.go` `TestRouteWithCookiesNeedsCSRF`, `connections_test.go` `TestValidateExternalURL`, `serve_test.go` `TestNoRequestHeaderSkipsTheMiddleware` | Who may see which record (domain authorization). |
| A02 Security Misconfiguration | Secure defaults: CSP with nonce, HSTS over HTTPS, `X-Frame-Options`, `nosniff`, `Referrer-Policy`, COOP, `Permissions-Policy`; `Config.AllowedHosts`; `trilha dev` listens on loopback; `trilha audit` flags a missing secret, an exposed `/metrics`, a login with no rate limit | `security_test.go` `TestDefaultSecurityHeaders`, `host_test.go` `TestAllowedHostsDoAmbiente`, `cmd/trilha/dev_test.go`, `cmd/trilha/audit_test.go` | `AllowedHosts` is off by default; the proxy, TLS certificate and host hardening are yours. |
| A03 Software Supply Chain Failures | Zero external dependencies in the runtime and the CLI; `govulncheck` and `go test -race` in `make security`; actions pinned by SHA; `go mod verify` and a CycloneDX SBOM per module on every release; `trilha new` writes a pinned CI workflow and Dependabot config | `deps_test.go` `TestNoExternalDeps`, `internal/scaffold/scaffold_test.go` `TestWriteShipsSupplyChainCIAndDependabot`, `release_script_test.go` (SBOM), [spec 191](specs/191-cadeia-de-suprimento/) | The release tag is annotated, not signed, until the owner configures a signing key; the dependencies of the app you write, and the modules `otel`, `sqltest`, `uitest` and `bench`, have their own `go.mod`. |
| A04 Cryptographic Failures | HMAC-SHA256 signed cookies with key rotation, AES-256-GCM `trilha.Seal` under an HKDF-derived key, PBKDF2-SHA256 for passwords, PKCE `S256` and `nonce` in OIDC, asymmetric-only ID token algorithms | `seal_test.go` `TestSealRecusaOQueFoiMexido`, `auth/local_test.go` `TestHashPBKDF2VaiEVolta`, `auth/auth_test.go` `TestSymmetricAndNoneAreRefused` | Encryption at rest, key storage and rotation of `TRILHA_SECRET` (see "What the framework does not do"). |
| A05 Injection | `h` escapes text and attributes, `tmpl` escapes per context, `h.Raw` is the explicit exit; spreadsheet cells starting with `=`, `+`, `-`, `@` are neutralised; `Redirect` refuses an address that leaves the site | `h/node_test.go` `TestEscapesTextAndAttributes`, `csv_test.go`, `hint_test.go` `TestRedirectRecusaSairDoSite` | SQL, shell and other-service calls made by your handlers after `Bind`; `h.Raw` input. |
| A06 Insecure Design | A process, not a runtime control: every change names its journey, risk and trust boundaries in its spec, follows NIST SSDF and ASVS Level 2, and the secure option is the default (constitution VII, [`SECURITY-BASELINE.md`](SECURITY-BASELINE.md)); this document is the threat model | `.specify/memory/constitution.md`, `specs/*/spec.md` | The design of your app: no framework can know your abuse cases. |
| A07 Authentication Failures | OIDC with `state`, `nonce`, PKCE and JWKS verification; `auth.Sessions` with a new session identifier on login, constant-time hash comparison; `Store` revokes at once; rate limiting, and `trilha audit` warns about a login without it | `auth/auth_test.go` `TestCallbackRefusals`, `auth/local_test.go`, `cmd/trilha/audit.go` | Password policy, MFA and account recovery (the identity provider's, or yours). |
| A08 Software or Data Integrity Failures | Signed cookies and sealed values fail on any change; webhook HMAC verification; `trilha_gen.go` is committed and `gen --check` fails when it is stale; no shipped file imports `encoding/gob`, `plugin` or `unsafe`, and `Bind` fills a struct the handler declared, never a type the payload names | `webhook/hmac_test.go` `TestVerifyHMAC`, `internal/gen/gen_test.go`, `deps_test.go` `TestNoPayloadDrivenDeserializationPackages` | Integrity of the artifacts you deploy (image signing, provenance). |
| A09 Security Logging and Alerting Failures | Every block (CSRF, 401/403, 413, 429, host, panic) is a `SecurityEvent`: `slog.Warn`, a metric and `Config.OnSecurityEvent`; request id in log and error body; audit trail for API keys, with `Via` | `security_test.go` `TestSecurityEventsForCSRFAndAuth`, `metrics_test.go` `TestSecurityEventAndPanicAreCounted` | Alerting and retention (your monitoring), and an audit trail of business decisions. |
| A10 Mishandling of Exceptional Conditions | A panic is recovered at the edge, counted and answered as 500; a 5xx carries no detail outside `Dev`; a refused OIDC callback is a generic 401 while the cause reaches the app through `HTTPError.Err`; the body limit answers 413 instead of failing open | `metrics_test.go` `TestSecurityEventAndPanicAreCounted`, `auth/auth_test.go` `TestCallbackRefusalCauseReachesTheApp` | What your handler does when a database or an upstream fails. |

## OWASP Top 10 for Agentic Applications 2026

The list is ASI01 to ASI10 of the OWASP GenAI Security Project. Only what touches `ai`,
`ai/mcp` and `trilha mcp` is mapped, and most of this class is not solved by a framework.

| Item | Control | Proof | Not covered |
|---|---|---|---|
| ASI01 Agent Goal Hijack | None at runtime. `approval` is the queue where a person decides, if your app puts one in front of an action. | `approval/approval_test.go` | Prompt injection is not detected or filtered. |
| ASI02 Tool Misuse and Exploitation | `mcp.FromRoutes` lists only routes the caller's key may call and runs the route's whole chain (key, policy, rate limit); `Include` is an allow-list; `trilha mcp` is read-only unless `--write`, with allow-listed arguments | `ai/mcp/fromroutes_test.go` `TestFromRoutesFiltersByTheCallersKey`, `TestIncludeMatchesPrefixesAndExactPaths`, `cmd/trilha/mcp_test.go` `TestMCPWritingToolIsNotOfferedByDefault`, `TestMCPGenerateRefusesWhatItShouldNeverRun` | What a tool you wrote does. |
| ASI03 Identity and Privilege Abuse | A tool call carries the caller's key, never a service identity, and the audit trail records `Via` "mcp" with the key's subject | `ai/mcp/fromroutes_test.go` `TestFromRoutesAuditsTheKeyViaMCP` | Delegation between agents. |
| ASI04 Agentic Supply Chain | The framework itself: zero dependencies, SBOM (A03 above) | `deps_test.go` | The MCP servers an `ai/mcp` client connects to are whatever you configure; they are not vetted. |
| ASI05 Unexpected Code Execution | `trilha mcp` runs no shell: a program plus an argument slice, one command at a time, with a deadline and an output cap | `cmd/trilha/mcp_test.go` | Code your own tools execute. |
| ASI06 Memory and Context Poisoning | None | none | History handed to a model is not sanitised. |
| ASI07 Insecure Inter-Agent Communication | None: handoffs in `ai` are in-process calls | `ai/agent_test.go` `TestHandoff` | Authentication between agents over the network. |
| ASI08 Cascading Failures | `Agent.MaxTurns` ends a loop (`ErrMaxTurns`); a request body of the MCP server is capped at 4 MiB, `trilha mcp` caps time and output per call | `ai/agent_test.go` `TestRunMaxTurns`, `ai/mcp/server.go` | Budgets in tokens or money. |
| ASI09 Human-Agent Trust Exploitation | None | none | How the interface presents a model's claim. |
| ASI10 Rogue Agents | None beyond the audit trail of ASI03 and `MaxTurns` | as above | Behavioural monitoring, a kill switch. |

## What the framework does not do for you

- Decide who may see what (domain authorization).
- Store secrets, rotate them, or keep them out of your logs.
- Protect what your handler does with the data after `Bind` — SQL, shell, other people's APIs.
- Absorb a volumetric attack, or replace a WAF.
- Redirect to a canonical host (`www` → apex): declare the hosts you answer for, and route the
  rest at the proxy.
- Encrypt anything at rest.

## Keeping this document honest

Every line above points at code in this repository. When a control changes, this file changes
in the same commit — the same rule the public documentation follows. Reviewed against
[spec 004](specs/004-seguranca/) (headers, CSRF, signed cookies, rate limiting),
[spec 014](specs/014-observabilidade/) (events, probes, metrics) and
[spec 034](specs/034-modelo-de-ameacas/) (this document and `AllowedHosts`).
