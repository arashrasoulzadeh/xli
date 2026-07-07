// Package watch provides a generic, subject-agnostic polling engine.
// It owns only the timing loop; what is checked (Check) and what happens
// with each result (OnCheck) are supplied by the caller, so the same
// engine can drive a network checker today and something unrelated
// (a queue depth, a process, a file) tomorrow.
package watch

import (
	"context"
	"time"
)

// Check reports whether the watched subject is currently "up".
type Check func() bool

// OnCheck runs after every Check call with its result. Returning a
// non-nil error stops the Watcher.
type OnCheck func(up bool) error

// Watcher polls Check on a fixed interval and invokes OnCheck after each
// poll, starting with an immediate check before the first tick.
type Watcher struct {
	Check   Check
	OnCheck OnCheck
}

// Run blocks, polling every interval until OnCheck returns an error or
// ctx is canceled (e.g. by a caught SIGINT/SIGTERM), in which case Run
// returns nil — cancellation is a clean stop, not a failure.
func (w *Watcher) Run(ctx context.Context, interval time.Duration) error {
	if err := w.tick(); err != nil {
		return err
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := w.tick(); err != nil {
				return err
			}
		}
	}
}

func (w *Watcher) tick() error {
	up := w.Check()
	if w.OnCheck == nil {
		return nil
	}
	return w.OnCheck(up)
}
