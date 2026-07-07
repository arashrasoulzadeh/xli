// Package report tracks boolean up/down-style state changes, decoupled
// from both what drives the polling (e.g. helpers/watch.Watcher) and how
// a reportable change gets rendered (e.g. helpers/output.Printer).
package report

// StateTracker decides whether a state check is worth reporting to the
// user: any transition, or every "up" call when verbose.
type StateTracker struct {
	verbose bool
	last    *bool
}

// NewStateTracker builds a StateTracker. When verbose is true,
// ShouldReport also returns true on every "up" call, not just
// transitions into it.
func NewStateTracker(verbose bool) *StateTracker {
	return &StateTracker{verbose: verbose}
}

// ShouldReport records the current state and reports whether this call
// is worth surfacing: a transition, or an "up" call when verbose.
func (t *StateTracker) ShouldReport(up bool) bool {
	changed := t.last == nil || *t.last != up
	report := changed || (up && t.verbose)
	t.last = &up
	return report
}
