package room

import (
	"context"
	"time"
)

// Clock is the time a Loop runs on. The zero Loop uses the machine's.
type Clock interface {
	Now() time.Time
	// Sleep waits d, or until ctx is done, and answers ctx.Err().
	Sleep(ctx context.Context, d time.Duration) error
}

type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }
func (realClock) Sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Loop calls a step at a fixed rate. A time.Ticker drops the ticks the
// receiver was late for, and a simulation driven by it runs slow under load;
// Loop owes them instead, and pays with steps in a row.
type Loop struct {
	// Every is the length of a step: time.Second / 30.
	Every time.Duration
	// MaxSteps is how many steps in a row pay a delay (default 5). What is
	// owed beyond it is forgiven: a machine that cannot keep up would
	// otherwise owe more at every turn and never answer again.
	MaxSteps int
	// Clock replaces the machine's clock, for a test.
	Clock Clock
	// Took is told how long each step took, and Skipped how many were
	// forgiven.
	Took    func(time.Duration)
	Skipped func(n int)
}

// Run calls step until it returns an error or ctx is done, and answers that
// error; the end of ctx answers ctx.Err(). tick counts the calls from 0 with
// no gaps, forgiven steps not included: a step is always Every of simulated
// time, never more.
func (l Loop) Run(ctx context.Context, step func(tick uint64) error) error {
	if l.Every <= 0 {
		panic("room: Loop.Every must be positive")
	}
	clock, max := l.Clock, l.MaxSteps
	if clock == nil {
		clock = realClock{}
	}
	if max <= 0 {
		max = 5
	}
	// due is on the grid start + n×Every, so an error of one turn is never
	// carried to the next one.
	due := clock.Now()
	for tick := uint64(0); ; {
		now := clock.Now()
		if owed := int(now.Sub(due) / l.Every); owed >= max {
			skip := owed - max + 1
			due = due.Add(time.Duration(skip) * l.Every)
			if l.Skipped != nil {
				l.Skipped(skip)
			}
		}
		for n := 0; n < max && !due.After(now); n++ {
			if err := ctx.Err(); err != nil {
				return err
			}
			began := clock.Now()
			if err := step(tick); err != nil {
				return err
			}
			if l.Took != nil {
				l.Took(clock.Now().Sub(began))
			}
			tick++
			due = due.Add(l.Every)
		}
		if err := clock.Sleep(ctx, due.Sub(clock.Now())); err != nil {
			return err
		}
	}
}

// Loop runs step every so often until ctx ends, step fails, or the room is
// over, with the metrics of the hub. For the other knobs, use LoopWith.
func (r *Room[K, M]) Loop(ctx context.Context, every time.Duration, step func(tick uint64) error) error {
	return r.LoopWith(ctx, Loop{Every: every}, step)
}

// LoopWith is Loop with the knobs of l. Took and Skipped are called beside the
// metrics of the hub, on the goroutine of the step: a room that records a
// replay or tells its members about a jump does it in Skipped.
func (r *Room[K, M]) LoopWith(ctx context.Context, l Loop, step func(tick uint64) error) error {
	took, skipped := l.Took, l.Skipped
	l.Took = func(d time.Duration) {
		r.m.took(d)
		if took != nil {
			took(d)
		}
	}
	l.Skipped = func(n int) {
		r.m.skipped(n)
		if skipped != nil {
			skipped(n)
		}
	}
	return l.Run(ctx, step)
}
