package trilha

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// SocketOpts says who may open a long connection and what keeps it open; see
// Ctx.Socket.
type SocketOpts struct {
	// Origins are other origins allowed to connect, whole and exact:
	// "https://app.example.com". The host of the request itself always may.
	Origins []string
	// Key is who is connecting, usually the user's id. It is what MaxPerKey
	// counts.
	Key string
	// MaxPerKey is how many connections one Key may hold at once (0 = no
	// limit). The one over it is refused with 429.
	MaxPerKey int
	// Messages limits what this connection sends, one token per call of
	// Socket.Allow (zero = no limit).
	Messages RateLimit
	// Check is asked every CheckEvery (default 1 minute) whether the
	// connection may stay: the session that was valid at the handshake expires,
	// is revoked, loses a role. An error ends the connection with 1008. It runs
	// outside the request, so capture what it needs and do not touch the Ctx.
	Check func(ctx context.Context) error
	// CheckEvery is the interval of Check.
	CheckEvery time.Duration
}

// Close codes of RFC 6455 the framework ends a connection with.
const (
	SocketGoingAway = 1001 // the server is shutting down
	SocketPolicy    = 1008 // Check refused, or the app decided so
)

// ErrSocketClosed is the cause of Socket.Context once the connection ended.
var ErrSocketClosed = errors.New("trilha: the connection ended")

// Socket is the framework's side of one long connection: who counts it, who
// ends it and when. The protocol is the library's — Trilha never reads or
// writes a frame.
type Socket struct {
	app    *App
	key    string
	route  string
	ctx    context.Context
	cancel context.CancelCauseFunc
	lim    *Limiter

	mu    sync.Mutex
	end   func(code int, reason string)
	code  int // set once ended by the framework
	why   string
	freed bool
}

// Socket guards the opening of a WebSocket and registers it. Call it before
// the library's Accept, in a route.go whose middleware already asked for a
// session, and defer Done:
//
//	func GET(c *trilha.Ctx) error {
//		s, err := c.Socket(trilha.SocketOpts{Key: user.ID, MaxPerKey: 5})
//		if err != nil {
//			return err // 403 for another origin, 429, 503 on the way out
//		}
//		defer s.Done()
//		conn, err := websocket.Accept(c.Writer(), c.Request(), nil)
//		if err != nil {
//			return nil // Accept already answered
//		}
//		s.OnEnd(func(code int, reason string) { conn.Close(websocket.StatusCode(code), reason) })
//		return serve(s.Context(), conn)
//	}
//
// The Origin is checked because nothing else is: the browser sends the
// session's cookie with a handshake from any site, no CORS preflight comes
// before it, and a GET carries no CSRF token (cross-site WebSocket hijacking).
// A request without Origin is not a browser and passes; what stops it is the
// session.
func (c *Ctx) Socket(o SocketOpts) (*Socket, error) {
	if !originAllowed(c.r, o.Origins) {
		c.app.securityEvent(c, "origin", http.StatusForbidden)
		return nil, &HTTPError{Code: http.StatusForbidden, Message: "origin not allowed"}
	}
	s := &Socket{app: c.app, key: o.Key, route: c.Pattern()}
	if o.Messages.RPS > 0 {
		s.lim = NewLimiter(o.Messages)
	}
	// Not the request's context: net/http cancels it when the handler returns,
	// and a hijacked connection has nobody watching the client for it.
	s.ctx, s.cancel = context.WithCancelCause(context.WithoutCancel(c.r.Context()))
	if err := c.app.sockets.add(s, o.MaxPerKey); err != nil {
		s.cancel(err)
		return nil, err
	}
	if c.app.instrument {
		c.app.mSockets.With(s.route).Add(1)
	}
	if o.Check != nil {
		every := o.CheckEvery
		if every <= 0 {
			every = time.Minute
		}
		go s.watch(o.Check, every)
	}
	return s, nil
}

func originAllowed(r *http.Request, extra []string) bool {
	all := r.Header.Values("Origin")
	if len(all) == 0 {
		return true
	}
	if len(all) > 1 {
		return false
	}
	u, err := url.Parse(all[0])
	if err != nil || u.Host == "" { // "null" lands here
		return false
	}
	return strings.EqualFold(u.Host, r.Host) || slices.ContainsFunc(extra, func(o string) bool {
		return strings.EqualFold(strings.TrimSuffix(o, "/"), all[0])
	})
}

// Context is cancelled when the connection has to end, whoever decided it;
// context.Cause says why. Give it to every read and write.
func (s *Socket) Context() context.Context { return s.ctx }

// OnEnd says how to close the connection with a code and a reason, which is
// the library's Close. It is called at most once, when the framework ends the
// connection: on shutdown (1001), when Check refuses (1008), by End. If that
// already happened, it is called right away.
func (s *Socket) OnEnd(fn func(code int, reason string)) {
	s.mu.Lock()
	code, why := s.code, s.why
	if code == 0 {
		s.end = fn
	}
	s.mu.Unlock()
	if code != 0 {
		fn(code, why)
	}
}

// End closes the connection with a code and a reason, and cancels Context once
// the closing is done.
func (s *Socket) End(code int, reason string) {
	s.mu.Lock()
	if s.code != 0 || s.freed {
		s.mu.Unlock()
		return
	}
	s.code, s.why = code, reason
	fn := s.end
	s.mu.Unlock()
	if fn != nil {
		fn(code, reason)
	}
	s.cancel(ErrSocketClosed)
}

// Allow takes one token of SocketOpts.Messages, for each message read. False
// means the client is sending more than it may: drop the message, or End the
// connection with SocketPolicy.
func (s *Socket) Allow() bool {
	if s.lim == nil {
		return true
	}
	ok, _ := s.lim.Allow("")
	return ok
}

// Done takes the connection off the register. Defer it: a connection that is
// not done holds the shutdown until its deadline.
func (s *Socket) Done() {
	s.mu.Lock()
	if s.freed {
		s.mu.Unlock()
		return
	}
	s.freed = true
	s.mu.Unlock()
	s.cancel(ErrSocketClosed)
	if s.app.instrument {
		s.app.mSockets.With(s.route).Add(-1)
	}
	s.app.sockets.remove(s)
}

func (s *Socket) watch(check func(context.Context) error, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-t.C:
			if err := check(s.ctx); err != nil {
				if s.ctx.Err() == nil {
					s.app.log.Info("trilha: socket ended by its check", "route", s.route, "err", err)
				}
				// The reason goes to the client, so it does not carry the error.
				s.End(SocketPolicy, "session ended")
				return
			}
		}
	}
}

// sockets is the register of the open connections.
type sockets struct {
	mu     sync.Mutex
	open   map[*Socket]struct{}
	perKey map[string]int
	closed bool
	wg     sync.WaitGroup
}

func (r *sockets) add(s *Socket, max int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return &HTTPError{Code: http.StatusServiceUnavailable, Message: "shutting down"}
	}
	if max > 0 && s.key != "" && r.perKey[s.key] >= max {
		return &HTTPError{Code: http.StatusTooManyRequests, Message: "too many open connections"}
	}
	if r.open == nil {
		r.open, r.perKey = map[*Socket]struct{}{}, map[string]int{}
	}
	r.open[s] = struct{}{}
	r.perKey[s.key]++
	r.wg.Add(1)
	return nil
}

func (r *sockets) remove(s *Socket) {
	r.mu.Lock()
	delete(r.open, s)
	if r.perKey[s.key]--; r.perKey[s.key] <= 0 {
		delete(r.perKey, s.key)
	}
	r.mu.Unlock()
	r.wg.Done()
}

// endSockets refuses new connections, ends the open ones with 1001 and waits
// for their handlers. A client that does not answer the close — a phone that
// went to sleep — gets half of the time; then its context is cancelled, which
// cuts it, and the other half is for the handlers to notice.
func (a *App) endSockets(ctx context.Context) error {
	r := &a.sockets
	r.mu.Lock()
	r.closed = true
	open := make([]*Socket, 0, len(r.open))
	for s := range r.open {
		open = append(open, s)
	}
	r.mu.Unlock()
	for _, s := range open { // each close may wait for its client
		go s.End(SocketGoingAway, "server shutting down")
	}
	polite, cancel := ctx, context.CancelFunc(func() {})
	if end, ok := ctx.Deadline(); ok {
		polite, cancel = context.WithTimeout(ctx, time.Until(end)/2)
	}
	defer cancel()
	if waitFor(polite, &r.wg) {
		return nil
	}
	for _, s := range open {
		s.cancel(ErrSocketClosed)
	}
	if waitFor(ctx, &r.wg) {
		return nil
	}
	return errors.New("trilha: the handler of a socket did not return in time (Timeouts.Shutdown); it was left behind")
}

// WebSocket serves the app on a real port of the loopback — a handshake needs
// a connection, and the recorder of the other requests has none — and returns
// what the library's Dial takes: the ws:// address of target and the headers,
// with the cookies this client holds and the Origin a page of the app would
// send.
//
//	url, header := c.WebSocket("/ws")
//	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header})
//
// The options change the handshake: WithHeader("Origin", "https://evil.example")
// is how a test proves the refusal. The server goes away with the test.
func (c *TestClient) WebSocket(target string, opts ...TestOption) (url string, header http.Header) {
	c.t.Helper()
	cl, ok := c.t.(interface{ Cleanup(func()) })
	if !ok {
		c.t.Fatalf("trilha: WebSocket needs a *testing.T: the server it starts is closed by Cleanup")
		return "", nil
	}
	srv := httptest.NewServer(c.handler)
	cl.Cleanup(srv.Close)
	cl.Cleanup(srv.CloseClientConnections) // runs first: Close waits for them

	o := newTestOptions(opts)
	header = http.Header{"Origin": {srv.URL}}
	for name, vs := range o.header {
		header[http.CanonicalHeaderKey(name)] = vs
	}
	cookies := map[string]string{}
	for name, v := range c.jar {
		cookies[name] = v
	}
	for name, v := range o.cookies {
		cookies[name] = v
	}
	for name, v := range o.signed {
		cookies[name] = c.sign(name, v)
	}
	var pairs []string
	for _, name := range sortedKeys(cookies) {
		pairs = append(pairs, (&http.Cookie{Name: name, Value: cookies[name]}).String())
	}
	if len(pairs) > 0 {
		header.Set("Cookie", strings.Join(pairs, "; "))
	}
	return "ws" + strings.TrimPrefix(srv.URL, "http") + target, header
}
