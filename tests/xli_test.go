package tests

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Result is what a completed xli subprocess produced.
type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// run executes "xli <args...>" as a real subprocess, waits up to
// timeout for it to finish, and captures its output and exit code.
func run(t *testing.T, timeout time.Duration, args ...string) Result {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, binPath, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0
	var exitErr *exec.ExitError
	switch {
	case errors.As(err, &exitErr):
		exitCode = exitErr.ExitCode()
	case ctx.Err() != nil:
		t.Fatalf("xli %v did not finish within %s (stdout=%q stderr=%q)", args, timeout, stdout.String(), stderr.String())
	case err != nil:
		t.Fatalf("run xli %v: %v", args, err)
	}

	return Result{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: exitCode}
}

// start launches "xli <args...>" as a background subprocess (for tests
// that need to signal it while it's running, e.g. watch's SIGINT
// handling) and returns the running command plus its output buffers.
func start(t *testing.T, args ...string) (*exec.Cmd, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()

	cmd := exec.Command(binPath, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		t.Fatalf("start xli %v: %v", args, err)
	}
	return cmd, &stdout, &stderr
}

// assertHelpListsCommands runs "xli <args...>" (typically a group with
// no subcommand) and asserts its help output lists every name in want.
// Shared by root/os/hardware's "no subcommand shows help" tests.
func assertHelpListsCommands(t *testing.T, args []string, want []string) {
	t.Helper()

	res := run(t, 5*time.Second, args...)
	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	for _, name := range want {
		if !strings.Contains(res.Stdout, name) {
			t.Errorf("%v help output missing %q command:\n%s", args, name, res.Stdout)
		}
	}
}

// runUntilInterrupted starts "xli <args...>", waits settle for it to do
// its thing, sends a real SIGINT, and asserts it exits cleanly (exit 0)
// — proving the real os/signal wiring works, not just context
// cancellation in isolation. Returns stdout.
func runUntilInterrupted(t *testing.T, settle time.Duration, args ...string) string {
	t.Helper()

	cmd, stdout, stderr := start(t, args...)

	time.Sleep(settle)
	if err := cmd.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatalf("send SIGINT: %v", err)
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("expected a clean exit after SIGINT, got: %v (stderr=%s)", err, stderr.String())
		}
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatal("xli did not exit within 5s of SIGINT")
	}

	return stdout.String()
}

// runWatchUntilInterrupted is runUntilInterrupted specialized for the
// "watch" command's usual settle time (long enough for at least one
// check to run).
func runWatchUntilInterrupted(t *testing.T, args ...string) string {
	t.Helper()
	return runUntilInterrupted(t, 1500*time.Millisecond, append([]string{"watch"}, args...)...)
}
