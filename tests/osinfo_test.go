package tests

import (
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestOS_Name(t *testing.T) {
	res := run(t, 5*time.Second, "os", "name")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	// runtime.GOOS reflects the OS this test (and the subprocess) is
	// actually running on, so this checks real output, not just "some
	// output happened".
	if !strings.Contains(res.Stdout, runtime.GOOS) {
		t.Errorf("stdout = %q, want it to mention the running OS %q", res.Stdout, runtime.GOOS)
	}
}

func TestOS_VersionJSON(t *testing.T) {
	res := run(t, 5*time.Second, "os", "version", "--format", "json")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	if !strings.Contains(res.Stdout, `"platform_version"`) {
		t.Errorf("stdout = %q, want it to contain platform_version", res.Stdout)
	}
}

func TestOS_FullYAML(t *testing.T) {
	res := run(t, 5*time.Second, "os", "full", "--format", "yaml")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	if !strings.Contains(res.Stdout, "hostname:") {
		t.Errorf("stdout = %q, want it to contain hostname", res.Stdout)
	}
}

func TestOS_NoSubcommandShowsHelp(t *testing.T) {
	assertHelpListsCommands(t, []string{"os"}, []string{"name", "version", "full"})
}
