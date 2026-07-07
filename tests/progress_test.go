package tests

import (
	"strings"
	"testing"
	"time"
)

func TestProgress_HardwareFullGrid(t *testing.T) {
	res := run(t, 5*time.Second, "hardware", "full", "--progress")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}

	lines := strings.Split(strings.TrimRight(res.Stdout, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2 (a 2-by-2 grid for 3 bars: CPU+RAM on row one, Disk on row two):\n%s", len(lines), res.Stdout)
	}
	if !strings.Contains(lines[0], "CPU") || !strings.Contains(lines[0], "RAM") {
		t.Errorf("row 1 = %q, want it to contain both CPU and RAM", lines[0])
	}
	if !strings.Contains(lines[1], "Disk") {
		t.Errorf("row 2 = %q, want it to contain Disk", lines[1])
	}
	for _, want := range []string{"█", "░", "%"} {
		if !strings.Contains(res.Stdout, want) {
			t.Errorf("stdout missing %q (bar rendering):\n%s", want, res.Stdout)
		}
	}
}

func TestProgress_FormatEqualsProgressIsEquivalent(t *testing.T) {
	res := run(t, 5*time.Second, "hardware", "cpu", "--format=progress")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	if !strings.Contains(res.Stdout, "CPU") {
		t.Errorf("stdout = %q, want a CPU bar", res.Stdout)
	}
}

func TestProgress_UnsupportedCommandErrors(t *testing.T) {
	res := run(t, 5*time.Second, "os", "name", "--progress")

	if res.ExitCode == 0 {
		t.Fatalf("exit code = 0, want non-zero: os name has no progress bars (stdout=%s)", res.Stdout)
	}
	if !strings.Contains(res.Stderr, "no progress bars") {
		t.Errorf("stderr = %q, want it to explain there are no progress bars", res.Stderr)
	}
}
