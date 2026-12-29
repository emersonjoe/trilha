package trilha

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sync"
	"time"
)

// service is one goroutine that lives as long as the process does.
type service struct {
	name string
	run  func(context.Context) error

	mu  sync.Mutex
	err error // why it died; nil while it runs, and after it ended well
}

// services is what the App keeps about them.
type services struct {
	mu      sync.Mutex
	all     []*service
	ctx     context.Context // nil until they start
	cancel  context.CancelFunc
	stopped bool
	wg      sync.WaitGroup
}

// Service registers work that lives while the process lives: the loop of a
// game, a consumer of a queue, a listener of the database. Call it in Setup.
//
//	a.Service("matches", func(ctx context.Context) error { … })
//
// The App starts it when it starts serving, after Setup returned, and cancels
// ctx on the way out — after the last request and the last socket ended, and
// before the OnShutdown hooks, so the pool a hook closes is still open while
// the service says goodbye. It waits for run to return within
// Timeouts.Shutdown.
//
// A service that returns an error or panics is dead: the log says why and the
// readiness probe fails under the name "service:<name>", which takes the
// instance out of the balancer. It is not started again, because only run
// knows whether starting again is safe — a loop around the part that may fail
// is that decision, written down. Returning nil is having finished, and leaves
// the instance ready.
//
// For work with a beginning and an end, see package task.
func (a *App) Service(name string, run func(ctx context.Context) error) {
	s := &service{name: name, run: run}
	sv := &a.services
	sv.mu.Lock()
	defer sv.mu.Unlock()
	for _, o := range sv.all {
		if o.name == name {
			panic("trilha: service registered twice: " + name)
		}
	}
	sv.all = append(sv.all, s)
	a.Check("service:"+name, func(context.Context) error {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.err
	})
	if sv.ctx != nil && !sv.stopped {
		a.startService(s)
	}
}

// StartServices starts what Service registered. ListenAndServe calls it; it is
// for whoever does not — an app mounted in another server through Handler, a
// test. Calling it again does nothing, and RunShutdown stops them.
func (a *App) StartServices() {
	sv := &a.services
	sv.mu.Lock()
	defer sv.mu.Unlock()
	if sv.ctx != nil || sv.stopped {
		return
	}
	sv.ctx, sv.cancel = context.WithCancel(context.Background())
	for _, s := range sv.all {
		a.startService(s)
	}
}

// startService runs s in its goroutine; services.mu is held.
func (a *App) startService(s *service) {
	ctx := a.services.ctx
	a.services.wg.Add(1)
	go func() {
		defer a.services.wg.Done()
		err := func() (err error) {
			defer func() {
				if v := recover(); v != nil {
					if a.instrument {
						a.mPanics.Inc()
					}
					err = fmt.Errorf("panic: %v\n%s", v, debug.Stack())
				}
			}()
			return s.run(ctx)
		}()
		if err == nil || (ctx.Err() != nil && errors.Is(err, ctx.Err())) {
			a.log.Debug("trilha: service ended", "service", s.name)
			return
		}
		a.log.Error("trilha: service died", "service", s.name, "err", err)
		s.mu.Lock()
		s.err = err
		s.mu.Unlock()
	}()
}

// stopServices cancels them and waits until ctx runs out.
func (a *App) stopServices(ctx context.Context) error {
	sv := &a.services
	sv.mu.Lock()
	sv.stopped = true
	if sv.cancel != nil {
		sv.cancel()
	}
	sv.mu.Unlock()
	if !waitFor(ctx, &sv.wg) {
		return errors.New("trilha: a service did not stop in time (Timeouts.Shutdown); it was left behind")
	}
	return nil
}

// waitFor waits for wg until ctx runs out, and says whether it finished.
func waitFor(ctx context.Context, wg *sync.WaitGroup) bool {
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
		return true
	case <-ctx.Done():
		select { // both ready: finished wins
		case <-done:
			return true
		default:
			return false
		}
	}
}

// shutdownBudget is how long each part of the way out may take.
func (a *App) shutdownBudget() (context.Context, context.CancelFunc) {
	d := or(a.cfg.Timeouts.Shutdown, 5*time.Second)
	if d <= 0 { // NoTimeout
		return context.WithCancel(context.Background())
	}
	return context.WithTimeout(context.Background(), d)
}
