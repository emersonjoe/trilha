---
title: Cookbook
description: The parts every app needs and no framework decides for you — database, session, upload, pagination, e-mail, scheduled task, Docker — with code that compiles.
---

"Learn" teaches the framework and "Reference" describes each symbol. This section answers a
third kind of question, the one that shows up on the second day: *how do I do the thing every
app does?* Open a database, keep someone logged in, receive a file, paginate a list, send an
e-mail, run a task every hour, put the whole thing in a container.

None of that is the framework's decision. Trilha has no ORM, no session store and no mailer —
what it has is a place for yours, and this is where the placing is written down.

| Page | What it answers | Recipe |
|---|---|---|
| [The management app](/cookbook/admin-app) | what `trilha new --template app` writes, and the afternoon from the command to production | eight of them |
| [Database](/cookbook/database) | pool, queries, transaction, migrations, sqlc | `store` |
| [Sessions](/cookbook/sessions) | login, signed cookie, current user, flash | `login` |
| [Uploads](/cookbook/uploads) | receive a file, validate it, store it, hand it back | `blob` |
| [CSV](/cookbook/csv) | export a spreadsheet Excel opens, import one with the error per cell | — |
| [A form in steps](/cookbook/wizard) | where step one lives while somebody is on step two | — |
| [A public link](/cookbook/public-link) | a form filled in with no login, and a code that verifies a document | — |
| [Files](/cookbook/files) | where an upload lives, how it comes back, and the orphan sweep | `blob` |
| [Pagination](/cookbook/pagination) | page and cursor, and the footer that goes with them | — |
| [E-mail](/cookbook/email) | SMTP in production, the log in dev, a body from a template | `mail` |
| [Background tasks](/cookbook/tasks) | queue, dedupe, retry with a name, the progress screen | `tasks` |
| [Webhooks](/cookbook/webhooks) | signed delivery, retry with backoff, the record of every attempt | `webhooks` |
| [Billing](/cookbook/billing) | plans, subscriptions on a closed state machine, the signed provider webhook, dunning | `billing` |
| [Notifications](/cookbook/notifications) | the person's channel, quiet hours, daily digest, per-channel limit, the outbox | `notify` |
| [Backoffice](/cookbook/backoffice) | `app/admin/` denied by default: users, audit, approvals, search | `admin` |
| [Scheduled tasks](/cookbook/scheduled-tasks) | a ticker that starts with the app and stops with it | — |
| [Installable app (PWA)](/cookbook/pwa) | manifest, icons and an install invitation that adapts to each browser | `pwa` |
| [Docker](/cookbook/docker) | a small image, the variables, the health probe | — |
| [Production checklist](/cookbook/production-checklist) | what to check before publishing, in order | — |
| [AI chat](/cookbook/ai-chat) | the key, the page's context, the history, the test with no key | — |
| [An AI agent](/cookbook/ai-agent) | tools over your data, a write that waits for a person, the steps, the trail | — |
| [Migration](/cookbook/migration) | plain `net/http` to Trilha, and between minor versions | — |
| [From Next.js](/cookbook/from-next) | the React pattern you know, and what replaces it here | — |
| [Leaving Next.js after React2Shell](/cookbook/after-react2shell) | what CVE-2025-55182 and CVE-2025-29927 were, and what the Trilha source shows about the same classes | — |

## Where the code comes from

Every Go block on these pages is copied from a file in
[`examples/cookbook`](https://github.com/emersonjoe/trilha/tree/main/examples/cookbook), which
is part of the repository's module: `go vet ./...` compiles it on every run, and a site test
checks that each block still appears, character for character, in the file it came from. A
recipe that stops compiling breaks the build before it can mislead anyone.

That has a price worth knowing about: the package uses the standard library only, like the
rest of the repository. So there is no database driver, no password hash and no metrics
client in it. Where one is needed, the page says which line to add and why it is not here.

:::note
The recipes assume the conventions from [Pages and routes](/learn/pages-and-routes) and the
`app/setup.go` from [App](/reference/app). If a snippet mentions `Setup`, it belongs in that
file; if it mentions `Config`, it runs before the app exists.
:::
