---
title: Leaving Next.js after React2Shell
description: What CVE-2025-55182 and CVE-2025-29927 were, and which parts of Trilha's design they do not map onto — each claim with the test or file that shows it.
---

Two Next.js-ecosystem vulnerabilities changed how people read a migration. This page says what
each one was, using the vendors' own write-ups, and then what the Trilha source shows about the
same *class* of failure. It is not a verdict that Trilha has no vulnerabilities: a report goes
to [`SECURITY.md`](https://github.com/emersonjoe/trilha/blob/main/SECURITY.md), and the
[threat model](https://github.com/emersonjoe/trilha/blob/main/SECURITY-MODEL.md) lists what is
open. It compares no benchmark or count with any other project.

## React2Shell, CVE-2025-55182

The React team describes it as an unauthenticated remote code execution in React Server
Components: a crafted HTTP request to a Server Function endpoint is deserialized by React, and
the attacker runs code on the server. React says apps were exposed even if they defined no Server
Functions, as long as they supported Server Components; it affected `react-server-dom-webpack`,
`-parcel` and `-turbopack` 19.0 to 19.2.0 and the frameworks that bundled them, Next.js among
them. Source: the React team's
[advisory](https://react.dev/blog/2025/12/03/critical-security-vulnerability-in-react-server-components),
3 December 2025.

The class is: *the server rebuilds structured objects and calls code from a client-supplied
payload format of the framework's own*. What Trilha's source shows:

- A Trilha page is a Go function that returns `h.Node`. There is no Server Component payload
  format and no endpoint that takes one; a "Server Action" is replaced by an ordinary `POST`
  beside the page (see [From Next.js to Trilha](/cookbook/from-next)).
- What the client sends is read by `c.Bind` into **a struct the handler declared**, field by
  field, by name (`bind.go`). The payload cannot name a type or a function to build or call.
- No shipped file of the main module imports `encoding/gob`, `plugin` or `unsafe`; the test
  `TestNoPayloadDrivenDeserializationPackages` (`deps_test.go`) fails if one does.
- The runtime has no dependencies outside the Go standard library (`TestNoExternalDeps`), so
  there is no bundled RSC package to be one version behind.

A React island (`c.Island`) runs in the browser. The server hands it props as data; the Go
process does not render React.

## The Next.js middleware bypass, CVE-2025-29927

Next.js used an internal, undocumented `x-middleware-subrequest` header to detect recursion and
skip Middleware, so a request carrying it could avoid Middleware checks, including the
authorization checks some apps put there. It was fixed in 14.2.25 and 15.2.3, with backports to
13.5.9 and 12.3.5; the report was disclosed on 27 February 2025 and public on 21 March. Source:
Vercel's
[postmortem](https://vercel.com/blog/postmortem-on-next-js-middleware-bypass) (the old
`nextjs.org/blog/cve-2025-29927` address redirects to it).

The class is: *an internal control signal that a client can also send*. What the Trilha source
shows:

- A route's middleware chain is attached to the route when `trilha_gen.go` registers it
  (`Middlewares` on the `Route`) and `App.run` executes it on every request to that route
  (`serve.go`). It is not selected by a request header.
- The one "skip the handler" mode, `App.Probe`, is a flag in the request's `context`, set in
  process; an HTTP client cannot put a value there (`probe.go`).
- `TestNoRequestHeaderSkipsTheMiddleware` (`serve_test.go`) sends the Next.js header in both
  spellings, `Trilha-Fragment`, and spoofed forwarding headers to a guarded route: the guard
  answers every time and the handler never runs.

`Trilha-Fragment` is a real request header: it asks for part of a page instead of the whole.
It does not touch the middleware chain; a guard that redirects answers a fragment request
with a `204` and `Trilha-Location`, as the test shows.

## What this does not change

- Authorization inside your domain is still yours: a guard that lets everyone in lets everyone in.
- Your own handlers can still deserialize or execute unsafely, or call a vulnerable library.
- Check `go.sum` and run `govulncheck`; the project written by `trilha new` has both in its CI.
