package tests

import (
	"strings"
	"testing"
	"time"
)

func TestWatch_InvalidDestination(t *testing.T) {
	res := run(t, 5*time.Second, "watch", "not a destination")

	if res.ExitCode == 0 {
		t.Fatalf("exit code = 0, want non-zero for an invalid destination (stdout=%s)", res.Stdout)
	}
	if !strings.Contains(res.Stderr, "invalid destination") {
		t.Errorf("stderr = %q, want it to mention the invalid destination", res.Stderr)
	}
}

func TestWatch_ExitsWhenDownAndExitOnFail(t *testing.T) {
	// A hostname that can't resolve fails fast and deterministically,
	// with no real reachability required.
	res := run(t, 5*time.Second, "watch", "nonexistent-domain-xyz-123.invalid")

	if res.ExitCode != 1 {
		t.Fatalf("exit code = %d, want 1 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	if !strings.Contains(res.Stderr, "is down") {
		t.Errorf("stderr = %q, want it to mention the destination is down", res.Stderr)
	}
}

// TestWatch_GracefulShutdownOnSIGINT verifies real OS signal handling:
// watch should stop cleanly (exit 0) on SIGINT instead of being killed
// mid-check. This can only be checked against a real subprocess and a
// real signal — an in-process context-cancellation test can't observe
// the os/signal wiring itself. Results are rendered via output.Printer
// to stdout, not logged to stderr.
func TestWatch_GracefulShutdownOnSIGINT(t *testing.T) {
	stdout := runWatchUntilInterrupted(t, "example.com", "--interval", "1s")

	if !strings.Contains(stdout, "https://example.com is up") {
		t.Errorf("expected a %q line on stdout, got: %s", "https://example.com is up", stdout)
	}
}

func TestWatch_JSONFormat(t *testing.T) {
	stdout := runWatchUntilInterrupted(t, "example.com", "--interval", "1s", "--format", "json")

	want := `{"destination":"https://example.com","up":true}`
	if !strings.Contains(stdout, want) {
		t.Errorf("stdout = %q, want it to contain %q", stdout, want)
	}
}
