package trilha

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// socketApp has one route that takes the connection over and writes, as text,
// the code the framework ends it with. No protocol: that is the library's, and
// examples/tempo-real tests the two together.
func socketApp(opts func(c *Ctx) SocketOpts, onSec func(SecurityEvent)) *App {
	a := New(Config{Logger: quiet(), Env: Prod, OnSecurityEvent: onSec,
		Timeouts: Timeouts{Shutdown: 2 * time.Second}, Observability: Observability{Metrics: "/metrics", Token: strings.Repeat("m", 32)}})
	a.Register(Route{Pattern: "/ws", Methods: map[string]HandlerFunc{"GET": func(c *Ctx) error {
		s, err := c.Socket(opts(c))
		if err != nil {
			return err
		}
		defer s.Done()
		conn, rw, err := c.Hijack()
		if err != nil {
			return err
		}
		defer conn.Close()
		s.OnEnd(func(code int, reason string) { fmt.Fprintf(conn, "end %d %s\n", code, reason) })
		allowed := 0
		for i := 0; i < 10; i++ {
			if s.Allow() {
				allowed++
			}
		}
		fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: x\r\nConnection: Upgrade\r\n\r\nopen %d\n", allowed)
		rw.Flush()
		go func() { // the client hanging up is a read that fails
			_, _ = rw.ReadByte()
			s.Done()
		}()
		<-s.Context().Done()
		if !errors.Is(context.Cause(s.Context()), ErrSocketClosed) {
			return errors.New("no cause")
		}
		return nil
	}}})
	return a
}

type sock struct {
	conn net.Conn
	br   *bufio.Reader
	res  *http.Response
}

func (s sock) line(t *testing.T) string {
	t.Helper()
	_ = s.conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	l, err := s.br.ReadString('\n')
	if err != nil {
		t.Fatalf("read: %v (%q)", err, l)
	}
	return strings.TrimSpace(l)
}

func dialSocket(t *testing.T, addr string, header http.Header) sock {
	t.Helper()
	u, err := url.Parse(addr)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("tcp", u.Host)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	req := "GET " + u.RequestURI() + " HTTP/1.1\r\nHost: " + u.Host + "\r\nConnection: Upgrade\r\nUpgrade: x\r\n"
	for k, vs := range header {
		for _, v := range vs {
			req += k + ": " + v + "\r\n"
		}
	}
	if _, err := conn.Write([]byte(req + "\r\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(conn)
	res, err := http.ReadResponse(br, nil)
	if err != nil {
		t.Fatal(err)
	}
	return sock{conn, br, res}
}

func openSockets(t *testing.T, c *TestClient, want int) {
	t.Helper()
	line := fmt.Sprintf(`trilha_sockets_open{route="/ws"} %d`, want)
	var last string
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		last = c.Get("/metrics", WithHeader("Authorization", "Bearer "+strings.Repeat("m", 32))).Body.String()
		if strings.Contains(last, line) {
			return
		}
	}
	t.Fatalf("never saw %q in:\n%s", line, last)
}

// #339 — the cookie goes with a handshake from any site, so the Origin is the
// only thing that tells ours from theirs.
func TestSocketChecksTheOrigin(t *testing.T) {
	var kinds []string
	a := socketApp(func(*Ctx) SocketOpts { return SocketOpts{Origins: []string{"https://app.example.com"}} },
		func(e SecurityEvent) { kinds = append(kinds, e.Kind) })
	c := NewTestClient(t, a)
	for origin, want := range map[string]int{
		"":                                     101, // the page of the app itself
		"https://app.example.com":              101,
		"https://evil.example":                 403,
		"https://app.example.com.evil.example": 403,
		"http://app.example.com":               403, // the scheme is part of the origin
		"null":                                 403,
	} {
		var opts []TestOption
		if origin != "" {
			opts = append(opts, WithHeader("Origin", origin))
		}
		addr, header := c.WebSocket("/ws", opts...)
		if got := dialSocket(t, addr, header).res.StatusCode; got != want {
			t.Errorf("Origin %q: %d, want %d", origin, got, want)
		}
	}
	if fmt.Sprint(kinds) != "[origin origin origin origin]" {
		t.Errorf("security events: %v", kinds)
	}
	// Not a browser: no Origin, and the session is what stops it.
	addr, header := c.WebSocket("/ws")
	header.Del("Origin")
	if got := dialSocket(t, addr, header).res.StatusCode; got != 101 {
		t.Errorf("without Origin: %d", got)
	}
}

func TestSocketLimitsPerKeyAndPerMessage(t *testing.T) {
	a := socketApp(func(c *Ctx) SocketOpts {
		return SocketOpts{Key: c.Query("u"), MaxPerKey: 2, Messages: RateLimit{RPS: .001, Burst: 3}}
	}, nil)
	c := NewTestClient(t, a)
	open := func(u string) sock {
		addr, header := c.WebSocket("/ws?u=" + u)
		return dialSocket(t, addr, header)
	}
	first := open("ana")
	if got := first.line(t); got != "open 3" {
		t.Fatalf("Allow let %s through, want 3", got)
	}
	open("ana")
	if got := open("ana").res.StatusCode; got != 429 {
		t.Fatalf("the third of the same key: %d", got)
	}
	if got := open("bia").res.StatusCode; got != 101 {
		t.Fatalf("another key: %d", got)
	}
	openSockets(t, c, 3)
	first.conn.Close()
	openSockets(t, c, 2)
	if got := open("ana").res.StatusCode; got != 101 {
		t.Fatalf("a closed connection gives its place back: %d", got)
	}
}

func TestSocketEndsWhenTheCheckRefuses(t *testing.T) {
	var expired atomic.Bool
	a := socketApp(func(*Ctx) SocketOpts {
		return SocketOpts{CheckEvery: 5 * time.Millisecond, Check: func(context.Context) error {
			if expired.Load() {
				return errors.New("session of ana revoked")
			}
			return nil
		}}
	}, nil)
	c := NewTestClient(t, a)
	addr, header := c.WebSocket("/ws")
	s := dialSocket(t, addr, header)
	s.line(t)
	time.Sleep(20 * time.Millisecond)
	openSockets(t, c, 1)
	expired.Store(true)
	if got := s.line(t); got != "end 1008 session ended" {
		t.Fatalf("%q: the reason goes to the client, so it says nothing of ours", got)
	}
	openSockets(t, c, 0)
}

// The way out: sockets first, with 1001, then the services, then the hooks.
func TestShutdownEndsSocketsThenServicesThenHooks(t *testing.T) {
	a := socketApp(func(*Ctx) SocketOpts { return SocketOpts{} }, nil)
	var order []string
	a.Service("loop", func(ctx context.Context) error {
		<-ctx.Done()
		order = append(order, "service")
		return nil
	})
	a.OnShutdown(func(a *App) error { order = append(order, "hook"); return nil })
	a.StartServices()
	c := NewTestClient(t, a)
	addr, header := c.WebSocket("/ws")
	s := dialSocket(t, addr, header)
	s.line(t)
	if err := a.RunShutdown(); err != nil {
		t.Fatal(err)
	}
	if got := s.line(t); got != "end 1001 server shutting down" {
		t.Fatal(got)
	}
	if fmt.Sprint(order) != "[service hook]" {
		t.Fatal(order)
	}
	openSockets(t, c, 0)
	addr, header = c.WebSocket("/ws")
	if got := dialSocket(t, addr, header).res.StatusCode; got != 503 {
		t.Fatalf("a handshake on the way out: %d", got)
	}
}
