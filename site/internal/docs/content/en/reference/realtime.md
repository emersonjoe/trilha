---
title: Real time
description: Ctx.Socket, the room package and App.Service — a WebSocket opened safely, people in the same room, a loop at a fixed rate, and all of it ending with the app.
---

A connection that stays open brings four questions a request never asks: who may open it, how many, who is told what, and how it ends. `examples/tempo-real` answers them in a small game: two players in a square, thirty steps a second, the server in charge.

## Do you need it?

| You need | Use |
|---|---|
| the server tells, the browser listens | [SSE](/reference/live): plain HTTP, reconnects by itself, no library |
| both talk, many times a second, or in binary | a WebSocket and `Ctx.Socket` |
| people see each other | the `room` package, over either one |

## Ctx.Socket

Trilha guards the connection and a library speaks the protocol. `go get github.com/coder/websocket` in **your** `go.mod`; any other that takes an `http.ResponseWriter` works the same. The smallest whole one:

```go
func GET(c *trilha.Ctx) error {
	quem, ok := c.Signed("jogador")
	if !ok {
		return &trilha.HTTPError{Code: 401, Message: "entre primeiro"}
	}
	s, err := c.Socket(trilha.SocketOpts{Key: quem, MaxPerKey: 3})
	if err != nil {
		return err // 403 para outra origem, 429 acima do limite, 503 no encerramento
	}
	defer s.Done()
	conn, err := websocket.Accept(c.Writer(), c.Request(), nil)
	if err != nil {
		return nil // o Accept já respondeu
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 10)
	s.OnEnd(func(code int, reason string) { conn.Close(websocket.StatusCode(code), reason) })
	for {
		tipo, msg, err := conn.Read(s.Context())
		if err != nil {
			return nil
		}
		if err := conn.Write(s.Context(), tipo, msg); err != nil {
			return nil
		}
	}
}
```

A middleware of the folder has already run, so `auth` protects this route like any other: without a session it is 401, before anything is opened.

| `SocketOpts` | What it does |
|---|---|
| `Origins []string` | other origins allowed, whole: `https://app.example.com`. The app's own host always is |
| `Key string`, `MaxPerKey int` | who is connecting and how many connections they may hold; over it, 429 |
| `Messages RateLimit` | a token per call of `s.Allow()`; false is a client sending more than it may |
| `Check func(ctx) error`, `CheckEvery` | asked every minute whether the connection may stay; an error ends it with 1008. The session that was valid at the handshake expires while the socket is open |

The size of a message is the library's: `conn.SetReadLimit` closes with 1009.

The **Origin** is checked because nothing else is. A browser sends the session's cookie with a handshake started by any site, with no CORS preflight before it, and a `GET` carries no CSRF token. Another origin gets 403 and an `origin` security event. A request without the header is not a browser; the session is what stops it.

`s.Context()` goes to every read and write: it is cancelled when the connection has to end. `s.OnEnd` is how the library closes it with a code, and `s.End(code, reason)` is you deciding so, with `trilha.SocketGoingAway` (1001), `trilha.SocketPolicy` (1008) or any code of the protocol. After it, `context.Cause(s.Context())` is `trilha.ErrSocketClosed`. `defer s.Done()` gives the place back.

The page needs nothing in its policy: `connect-src 'self'` covers `ws:` and `wss:` of the same host in the browsers the kit supports. Old Safari (reported up to 15.3) did not; for it, add the `wss://` address with `Security.CSPExtra`.

### In a test

A handshake needs a real connection, so the client serves the app on a loopback port and hands over what `Dial` takes — the address and the headers, with its cookies and the app's own `Origin`:

```go
c := trilha.NewTestClient(t, newApp())
url, header := c.WebSocket("/eco", trilha.WithSigned("jogador", "ana"))
conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header})
```

`trilha.WithHeader("Origin", "https://evil.example")` is how a test proves the refusal. `trilha dev` passes the upgrade along with nothing to configure.

## Rooms

`import "github.com/emersonjoe/trilha/room"` — who is connected to the same thing, and the goroutine that runs it. A room appears with its first member and goes away with the last:

```go
var Matches = room.New(room.Options[string, []byte]{
	Run:    run,
	Linger: 10 * time.Second,
	Slow:   room.DropOldest,
})

func run(ctx context.Context, r *room.Room[string, []byte]) error {
	var g game
	return r.Loop(ctx, time.Second/30, func(tick uint64) error {
		for _, said := range r.Inbox() {
			g.command(said.From.Who(), said.Msg)
		}
		g.step()
		r.Broadcast(g.snapshot())
		return nil
	})
}

func Setup(a *trilha.App) error {
	Matches.Attach(a, "matches")
	return nil
}
```

The route joins, drains the queue into the connection, and hands over what it reads:

```go
m, err := Matches.Join(matchID, user.ID)
if err != nil {
	return err
}
defer m.Leave()
// in a goroutine: from the room to the connection
for msg := range m.C() { … }
// in the read loop: from the connection to the room
m.Say(msg)
```

| `Options` | Default | What it does |
|---|---|---|
| `Run` | — | the life of one room; when it returns, the room is over and its members end with `ErrClosed`. A panic ends that room alone |
| `Linger` | 0 | how long an empty room waits for somebody to come back: a reload is not the end of a match |
| `Buffer` | 32 | messages waiting for one member, and from one member |
| `Slow` | `DropOldest` | what a full queue does |
| `MaxMembers` | — | over it, `Join` answers `ErrFull` |
| `OnePerWho` | false | joining again ends the older connection with `ErrReplaced` and takes its place, in a full room too: for a game, where two tabs would command one hero. Take the name from the session, or anybody throws anybody out |

`r.Presence()` lists who is in the room, once each, in order of arrival. `h.Broadcast(key, msg)`, `h.Presence(key)`, `h.Room(key)` and `h.Keys()` are for a route that is not in it — the admin's notice, the list of open matches. `Member.Send` queues for one member alone. A `Run` that waits for its members instead of for the clock selects on `r.Arrived()`.

### Order, and who does not keep up

Every member gets the messages in the order `Broadcast` was called, the same order for all. `Broadcast` never waits: a member whose queue is full loses its **oldest** message under `DropOldest`, right when each message is the whole state; under `Disconnect` it is out with `ErrSlow`, right when a lost message leaves it wrong. Never a swap, in either one.

A room that sends differences under `DropOldest` has to send the whole state to whoever lost one. The writer sees it in `m.Dropped()`, which counts what this member lost, and asks with `m.Say`; `Run` answers with `said.From.Send`.

Between two members, the order of `Inbox` is the network's. To replay a room, record what `Inbox` gave at each step, and not what each connection received.

### The loop

`r.Loop` runs the step at a fixed rate that does not drift: a late step is paid with steps in a row, up to five, and what is owed beyond that is forgiven and counted. A step is always the same length of simulated time. `r.LoopWith(ctx, room.Loop{…}, step)` takes the other knobs — `MaxSteps`, `Took`, and `Skipped`, which tells the room of the steps forgiven — and keeps the metrics. `room.Loop{…}.Run` is the same thing outside a room, with a `Clock` to replace in a test.

## App.Service

Work that lives while the process lives — a consumer, a listener of the database, the rooms above. It starts after `Setup`, when the app starts serving:

```go
a.Service("prices", func(ctx context.Context) error {
	for {
		if err := follow(ctx); ctx.Err() != nil {
			return nil
		} else if err != nil {
			a.Logger().Warn("prices", "err", err)
			time.Sleep(time.Second)
		}
	}
})
```

Returning an error, or panicking, is having **died**: the log says why and the readiness probe fails under `service:<name>`, which takes the instance out of the balancer. It is not started again; the loop above is that decision written down. Returning `nil` is having finished.

An app mounted through `Handler`, and a test, call `a.StartServices()` themselves. For work with an end, see [task](/reference/task).

## The way out

On SIGTERM: no new connection (503), every socket closed with 1001, then the services cancelled and waited for, then the `OnShutdown` hooks — so the pool a hook closes is still open for them. The sockets and the services have `Timeouts.Shutdown` each; a client that does not answer the close is cut at half of it. In the browser, reconnect with a delay that has chance in it, or a deploy brings everybody back in the same second.

## More than one instance

Rooms live in the memory of one process, and a deploy ends them. With two replicas, the people of one room have to land on the same one: make the balancer hash the path (`/ws/<room>`), or put a broker — NATS, Redis, `LISTEN/NOTIFY` — between them and `Broadcast` what arrives from it. The second one suits a room that only relays; a room with a `Run` has one owner, and only the first keeps it so.

## Metrics

| Series | Type | Labels |
|---|---|---|
| `trilha_sockets_open` | gauge | `route` |
| `trilha_rooms_open` | gauge | `hub` |
| `trilha_room_members` | gauge | `hub` |
| `trilha_room_dropped_total` | counter | `hub` |
| `trilha_room_step_seconds` | histogram | `hub` |
| `trilha_room_steps_skipped_total` | counter | `hub` |

No label carries a room's key: that would be a new series per match, forever. `trilha_room_steps_skipped_total` above zero is a machine that cannot keep the rate.
