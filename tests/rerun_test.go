package tests

import (
	"strings"
	"testing"
	"time"
)

func TestEvery_DisabledByDefault(t *testing.T) {
	// No -w/--every: a single run, exiting immediately on its own —
	// the pre-existing behavior must be completely unaffected.
	start := time.Now()
	res := run(t, 5*time.Second, "os", "name")
	elapsed := time.Since(start)

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	if elapsed > 2*time.Second {
		t.Errorf("took %s to exit without -w; want an immediate single run", elapsed)
	}
	if strings.Count(res.Stdout, "\n") != 1 {
		t.Errorf("stdout = %q, want exactly one line (one run)", res.Stdout)
	}
}

func TestEvery_BareFlagUsesDefaultInterval(t *testing.T) {
	// Bare -w (NoOptDefVal) should behave like --every=1000: at ~1.5s
	// of runtime, expect 2 runs (immediate + one at ~1s), not more.
	stdout := runUntilInterrupted(t, 1500*time.Millisecond, "os", "name", "-w")

	got := strings.Count(strings.TrimRight(stdout, "\n"), "\n") + 1
	if got < 2 || got > 3 {
		t.Errorf("got %d runs in 1.5s at the default (bare -w) interval, want 2-3:\n%s", got, stdout)
	}
}

func TestEvery_ExplicitIntervalRunsRepeatedly(t *testing.T) {
	// -w=<n> (equals form, required for an explicit value — see
	// registerEveryFlag's doc comment) at a fast interval should
	// produce several runs well within the settle window.
	stdout := runUntilInterrupted(t, 1*time.Second, "os", "name", "-w=100")

	got := strings.Count(strings.TrimRight(stdout, "\n"), "\n") + 1
	if got < 5 {
		t.Errorf("got %d runs in 1s at a 100ms interval, want at least 5:\n%s", got, stdout)
	}
}

func TestEvery_ClearsScreenBetweenRuns(t *testing.T) {
	const ansiClear = "\x1b[H\x1b[2J"

	stdout := runUntilInterrupted(t, 1*time.Second, "os", "name", "-w=100")

	if strings.Count(stdout, ansiClear) < 2 {
		t.Errorf("expected the ANSI clear sequence before each run, got:\n%q", stdout)
	}
}
