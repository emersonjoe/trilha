package trilha

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func readiness(t *testing.T, a *App) int {
	t.Helper()
	return get(t, a, "GET", "/_trilha/health/ready", "", nil).Code
}

// #340 — a dead service takes the instance out of the balancer; one that
// finished does not.
func TestDeadServiceFailsReadiness(t *testing.T) {
	for name, c := range map[string]struct {
		run  func(context.Context) error
		want int
	}{
		"error":    {func(context.Context) error { return errors.New("queue gone") }, 503},
		"panic":    {func(context.Context) error { panic("boom") }, 503},
		"finished": {func(context.Context) error { return nil }, 200},
	} {
		t.Run(name, func(t *testing.T) {
			a := New(Config{Logger: quiet(), Env: Prod, Observability: Observability{CacheFor: NoTimeout}})
			a.Service("s", c.run)
			if got := readiness(t, a); got != 200 {
				t.Fatalf("before starting: %d", got)
			}
			a.StartServices()
			a.StartServices()
			a.services.wg.Wait()
			if got := readiness(t, a); got != c.want {
				t.Fatalf("ready = %d, want %d", got, c.want)
			}
			if live := get(t, a, "GET", "/_trilha/health/live", "", nil).Code; live != 200 {
				t.Fatalf("live = %d", live)
			}
		})
	}
}

func TestServiceThatIgnoresTheShutdownIsLeftBehind(t *testing.T) {
	a := New(Config{Logger: quiet(), Env: Prod, Timeouts: Timeouts{Shutdown: 20 * time.Millisecond}})
	free := make(chan struct{})
	defer close(free)
	a.Service("deaf", func(context.Context) error { <-free; return nil })
	hook := false
	a.OnShutdown(func(*App) error { hook = true; return nil })
	a.StartServices()
	err := a.RunShutdown()
	if err == nil || !strings.Contains(err.Error(), "did not stop in time") || !hook {
		t.Fatalf("err = %v, hook ran = %v", err, hook)
	}
	// After the way out nothing starts anymore.
	a.Service("late", func(context.Context) error { t.Error("started after the shutdown"); return nil })
	a.StartServices()
}

func TestServiceRegisteredTwicePanics(t *testing.T) {
	a := New(Config{Logger: quiet()})
	a.Service("s", func(context.Context) error { return nil })
	defer func() {
		if recover() == nil {
			t.Fatal("two services with one name share one health check")
		}
	}()
	a.Service("s", func(context.Context) error { return nil })
}

// The real server: a service runs while it serves, and stops with it.
func TestListenAndServeRunsTheServices(t *testing.T) {
	a := New(Config{Logger: quiet(), Env: Prod, Addr: "256.0.0.1:1"})
	started, stopped := make(chan struct{}), make(chan struct{})
	a.Service("s", func(ctx context.Context) error { close(started); <-ctx.Done(); close(stopped); return nil })
	if err := a.ListenAndServe(); err == nil {
		t.Fatal("that address does not exist")
	}
	<-started
	<-stopped
}
