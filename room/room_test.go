package room

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersonjoe/trilha"
)

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func join[M any](t *testing.T, h *Hub[string, M], key, who string) *Member[string, M] {
	t.Helper()
	m, err := h.Join(key, who)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("never happened: %s", what)
}

func drain[M any](m *Member[string, M]) (out []M) {
	for msg := range m.C() {
		out = append(out, msg)
	}
	return out
}

func TestBroadcastReachesTheRoomAndOnlyIt(t *testing.T) {
	h := New(Options[string, int]{})
	a, b, other := join(t, h, "x", "ana"), join(t, h, "x", "bia"), join(t, h, "y", "caio")
	if n := h.Broadcast("x", 1); n != 2 {
		t.Fatalf("delivered to %d", n)
	}
	if h.Broadcast("nobody", 1) != 0 {
		t.Fatal("a room nobody opened has nobody in it")
	}
	b.Send(2)
	join(t, h, "x", "ana") // a second tab
	if got := h.Presence("x"); !slices.Equal(got, []string{"ana", "bia"}) {
		t.Fatalf("presence %v", got)
	}
	a.Leave()
	a.Leave()
	b.Leave()
	other.Leave()
	if got := fmt.Sprint(drain(a), drain(b), drain(other)); got != "[1] [1 2] []" {
		t.Fatal(got)
	}
	if a.Err() != nil || b.Send(3) {
		t.Fatal("who left is out, with no error")
	}
	if got := h.Keys(); !slices.Equal(got, []string{"x"}) { // the second tab
		t.Fatalf("rooms left open: %v", got)
	}
}

// A member that never reads does not hold the room, under either policy.
func TestSlowMember(t *testing.T) {
	for _, c := range []struct {
		policy Slow
		want   string
		err    error
	}{{DropOldest, "[96 97 98 99]", nil}, {Disconnect, "[0 1 2 3]", ErrSlow}} {
		h := New(Options[string, int]{Buffer: 4, Slow: c.policy})
		stuck, live := join(t, h, "x", "stuck"), join(t, h, "x", "live")
		for i := 0; i < 100; i++ {
			h.Broadcast("x", i)
			if got := <-live.C(); got != i {
				t.Fatalf("live got %d, want %d", got, i)
			}
		}
		if !errors.Is(stuck.Err(), c.err) {
			t.Fatalf("policy %d: %v", c.policy, stuck.Err())
		}
		stuck.Leave()
		if got := fmt.Sprint(drain(stuck)); got != c.want {
			t.Fatalf("policy %d: %s", c.policy, got)
		}
	}
}

// Every member sees the messages in one order, whoever sends them; run with
// -race, with people coming and going meanwhile.
func TestOneOrderForEverybodyUnderChurn(t *testing.T) {
	h := New(Options[string, int]{Buffer: 100000})
	a, b := join(t, h, "x", "a"), join(t, h, "x", "b")
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				h.Broadcast("x", g*1000+i)
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				m, err := h.Join("x", fmt.Sprint(g))
				if err != nil {
					t.Error(err)
					return
				}
				m.Say(1)
				h.Presence("x")
				m.Leave()
			}
		}()
	}
	wg.Wait()
	a.Leave()
	b.Leave()
	if x, y := drain(a), drain(b); len(x) != 4000 || !slices.Equal(x, y) {
		t.Fatalf("two orders: %d and %d messages", len(x), len(y))
	}
	if len(h.Keys()) != 0 {
		t.Fatal("the empty room stayed")
	}
}

func TestRunLivesAsLongAsTheRoom(t *testing.T) {
	var started, ended atomic.Int32
	h := New(Options[string, int]{Linger: 30 * time.Millisecond, Run: func(ctx context.Context, r *Room[string, int]) error {
		started.Add(1)
		<-ctx.Done()
		ended.Add(1)
		return ctx.Err()
	}})
	join(t, h, "x", "ana").Leave()
	again := join(t, h, "x", "ana") // within Linger: the same match
	time.Sleep(60 * time.Millisecond)
	if started.Load() != 1 || ended.Load() != 0 {
		t.Fatalf("a reload ended the room: started %d, ended %d", started.Load(), ended.Load())
	}
	again.Leave()
	eventually(t, "the empty room ends after Linger", func() bool { return ended.Load() == 1 && len(h.Keys()) == 0 })
}

// The end of Run is the end of the room, and a panic is the end of that room
// alone.
func TestRunEndsTheRoom(t *testing.T) {
	var log strings.Builder
	h := New(Options[string, string]{Logger: slog.New(slog.NewTextHandler(&log, nil)),
		Run: func(ctx context.Context, r *Room[string, string]) error {
			for {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-r.Arrived():
					for _, s := range r.Inbox() {
						if s.Msg == "boom" {
							panic("boom")
						}
						r.Broadcast(s.From.Who() + ": " + s.Msg)
					}
				}
			}
		}})
	bad, good := join(t, h, "bad", "ana"), join(t, h, "good", "bia")
	bad.Say("boom")
	<-bad.Done()
	if !errors.Is(bad.Err(), ErrClosed) || bad.Say("x") {
		t.Fatal(bad.Err())
	}
	good.Say("hi")
	if got := <-good.C(); got != "bia: hi" {
		t.Fatal(got)
	}
	fresh := join(t, h, "bad", "ana") // the key opens another room
	fresh.Say("again")
	if got := <-fresh.C(); got != "ana: again" {
		t.Fatal(got)
	}
	h.Close()
	if !strings.Contains(log.String(), "panic: boom") || strings.Count(log.String(), "level=ERROR") != 1 {
		t.Fatalf("log:\n%s", log.String())
	}
}

func TestLimits(t *testing.T) {
	h := New(Options[string, int]{Buffer: 2, MaxMembers: 1})
	m := join(t, h, "x", "ana")
	if _, err := h.Join("x", "bia"); !errors.Is(err, ErrFull) {
		t.Fatal(err)
	}
	if !m.Say(1) || !m.Say(2) || m.Say(3) {
		t.Fatal("one member filled the room's inbox")
	}
	if len(m.Room().Inbox()) != 2 || !m.Say(4) {
		t.Fatal("reading the inbox makes room")
	}
	h.Close()
	if _, err := h.Join("x", "ana"); !errors.Is(err, ErrClosed) || !errors.Is(m.Err(), ErrClosed) {
		t.Fatal(err, m.Err())
	}
}

// Attached, the shutdown of the app ends the loops and leaves no goroutine.
func TestAttachEndsWithTheApp(t *testing.T) {
	before := runtime.NumGoroutine()
	a := trilha.New(trilha.Config{Logger: quiet(), Env: trilha.Prod, Observability: trilha.Observability{Metrics: "/metrics"}})
	h := New(Options[int, uint64]{Buffer: 4, Run: func(ctx context.Context, r *Room[int, uint64]) error {
		return r.Loop(ctx, time.Millisecond, func(tick uint64) error { r.Broadcast(tick); return nil })
	}})
	h.Attach(a, "matches")
	handler := a.Handler()
	_ = handler
	a.StartServices()
	var ms []*Member[int, uint64]
	for i := 0; i < 20; i++ {
		m, err := h.Join(i%5, "p")
		if err != nil {
			t.Fatal(err)
		}
		<-m.C()
		ms = append(ms, m)
	}
	if err := a.RunShutdown(); err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		if !errors.Is(m.Err(), ErrClosed) {
			t.Fatalf("still in: %v", m.Err())
		}
	}
	eventually(t, "every goroutine is gone", func() bool { return runtime.NumGoroutine() <= before })
}

// fakeClock moves only when the loop sleeps or a step says it took time.
type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }
func (c *fakeClock) Sleep(ctx context.Context, d time.Duration) error {
	if d > 0 {
		c.now = c.now.Add(d)
	}
	return ctx.Err()
}

func TestLoopDoesNotDrift(t *testing.T) {
	stop := errors.New("stop")
	run := func(cost func(tick uint64) time.Duration, steps uint64) (elapsed time.Duration, skipped int) {
		c := &fakeClock{now: time.Unix(0, 0)}
		start := c.now
		err := Loop{Every: 10 * time.Millisecond, Clock: c, Skipped: func(n int) { skipped += n }}.
			Run(context.Background(), func(tick uint64) error {
				if tick == steps {
					return stop
				}
				c.now = c.now.Add(cost(tick))
				return nil
			})
		if err != stop {
			t.Fatal(err)
		}
		return c.now.Sub(start), skipped
	}
	// 300 steps that cost 3 ms each still take 3 s, not 3.9.
	if d, _ := run(func(uint64) time.Duration { return 3 * time.Millisecond }, 300); d != 3*time.Second {
		t.Fatalf("drifted: %v", d)
	}
	// One hiccup of 35 ms is paid back in full.
	if d, sk := run(func(n uint64) time.Duration {
		if n == 50 {
			return 35 * time.Millisecond
		}
		return 0
	}, 300); d != 3*time.Second || sk != 0 {
		t.Fatalf("hiccup: %v, skipped %d", d, sk)
	}
	// A stop of a second is forgiven past MaxSteps, and says so.
	if d, sk := run(func(n uint64) time.Duration {
		if n == 50 {
			return time.Second
		}
		return 0
	}, 300); d != 3*time.Second+time.Duration(sk)*10*time.Millisecond || sk < 90 {
		t.Fatalf("long stop: %v, skipped %d", d, sk)
	}
	// Steps that cost more than Every never lock the loop up.
	if _, sk := run(func(uint64) time.Duration { return 20 * time.Millisecond }, 100); sk == 0 {
		t.Fatal("an overloaded loop has to forgive")
	}
}

func TestLoopStopsWithTheContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	n := 0
	err := Loop{Every: time.Hour}.Run(ctx, func(uint64) error { n++; cancel(); return nil })
	if !errors.Is(err, context.Canceled) || n != 1 {
		t.Fatal(err, n)
	}
}

// Coming back takes the place of the connection that is still there, in a full
// room too, and nobody else's (#340, asked by the first game on it).
func TestOnePerWho(t *testing.T) {
	h := New(Options[string, int]{OnePerWho: true, MaxMembers: 2})
	old, other := join(t, h, "x", "ana"), join(t, h, "x", "bia")
	now := join(t, h, "x", "ana")
	if !errors.Is(old.Err(), ErrReplaced) || other.Err() != nil || now.Err() != nil {
		t.Fatalf("old %v, other %v, new %v", old.Err(), other.Err(), now.Err())
	}
	if _, err := h.Join("x", "caio"); !errors.Is(err, ErrFull) {
		t.Fatalf("a third person: %v", err)
	}
	old.Leave() // the ghost's defer must not take the new one out, nor end the room
	if got := fmt.Sprint(h.Presence("x")); got != "[bia ana]" {
		t.Fatalf("presence %s", got)
	}
	if n := h.Broadcast("x", 7); n != 2 || <-now.C() != 7 || old.Say(1) {
		t.Fatalf("broadcast reached %d", n)
	}
	// Alone in the room, the change of connection is not the room emptying.
	solo := join(t, h, "y", "ana")
	r := solo.Room()
	if again := join(t, h, "y", "ana"); again.Room() != r || h.Room("y") != r {
		t.Fatal("the room ended while its only member reconnected")
	}
}

func TestDroppedCountsWhatTheMemberLost(t *testing.T) {
	h := New(Options[string, int]{Buffer: 4})
	stuck, live := join(t, h, "x", "stuck"), join(t, h, "x", "live")
	for i := 0; i < 10; i++ {
		h.Broadcast("x", i)
		<-live.C()
	}
	if stuck.Dropped() != 6 || live.Dropped() != 0 {
		t.Fatalf("stuck lost %d, live %d", stuck.Dropped(), live.Dropped())
	}
}

// Who asks for Skipped goes on having the metrics of the hub.
func TestLoopWithKeepsTheMetrics(t *testing.T) {
	a := trilha.New(trilha.Config{Logger: quiet(), Env: trilha.Prod, Observability: trilha.Observability{Metrics: "/metrics", Token: strings.Repeat("m", 32)}})
	stop, told, steps := errors.New("stop"), 0, 0
	ended := make(chan error, 1)
	h := New(Options[string, int]{Run: func(ctx context.Context, r *Room[string, int]) error {
		c := &fakeClock{now: time.Unix(0, 0)}
		ended <- r.LoopWith(ctx, Loop{Every: time.Second, MaxSteps: 2, Clock: c,
			Skipped: func(n int) { told += n }, Took: func(time.Duration) { steps++ },
		}, func(tick uint64) error {
			if tick == 0 {
				c.now = c.now.Add(10 * time.Second)
			}
			if tick == 5 {
				return stop
			}
			return nil
		})
		return nil
	}})
	h.Attach(a, "m")
	defer h.Close()
	join(t, h, "x", "p")
	if err := <-ended; !errors.Is(err, stop) || told == 0 || steps != 5 {
		t.Fatalf("%v, told of %d, %d steps", err, told, steps)
	}
	rec, req := httptest.NewRecorder(), httptest.NewRequest("GET", "/metrics", nil)
	req.Header.Set("Authorization", "Bearer "+strings.Repeat("m", 32))
	a.Handler().ServeHTTP(rec, req)
	if want := fmt.Sprintf(`trilha_room_steps_skipped_total{hub="m"} %d`, told); !strings.Contains(rec.Body.String(), want) {
		t.Fatalf("no %s in\n%s", want, rec.Body)
	}
}
