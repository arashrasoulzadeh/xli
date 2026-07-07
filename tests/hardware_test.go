package tests

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestHardware_CPU(t *testing.T) {
	res := run(t, 5*time.Second, "hardware", "cpu")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	// gopsutil's logical core count should agree with runtime.NumCPU()
	// on the same machine — checking real ground truth, not just that
	// something printed.
	want := fmt.Sprintf("%d logical cores", runtime.NumCPU())
	if !strings.Contains(res.Stdout, want) {
		t.Errorf("stdout = %q, want it to contain %q", res.Stdout, want)
	}
}

func TestHardware_RAMJSON(t *testing.T) {
	res := run(t, 5*time.Second, "hardware", "ram", "--format", "json")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	if !strings.Contains(res.Stdout, `"total_mb"`) {
		t.Errorf("stdout = %q, want it to contain total_mb", res.Stdout)
	}
}

func TestHardware_Hard(t *testing.T) {
	res := run(t, 5*time.Second, "hardware", "hard")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	if !strings.Contains(res.Stdout, "disk") {
		t.Errorf("stdout = %q, want it to mention disk usage", res.Stdout)
	}
}

func TestHardware_Devices(t *testing.T) {
	res := run(t, 5*time.Second, "hardware", "devices")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	if runtime.GOOS != "windows" && !strings.Contains(res.Stdout, "-> /") {
		t.Errorf("stdout = %q, want it to list the root filesystem mount", res.Stdout)
	}
}

func TestHardware_FullYAML(t *testing.T) {
	res := run(t, 5*time.Second, "hardware", "full", "--format", "yaml")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	for _, want := range []string{"cpu:", "ram:", "disk:", "devices:"} {
		if !strings.Contains(res.Stdout, want) {
			t.Errorf("stdout missing %q section:\n%s", want, res.Stdout)
		}
	}
}

func TestHardware_NoSubcommandShowsHelp(t *testing.T) {
	assertHelpListsCommands(t, []string{"hardware"}, []string{"cpu", "ram", "hard", "devices", "full"})
}
