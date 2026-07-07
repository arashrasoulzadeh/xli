package tests

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestPing_InvalidDestination(t *testing.T) {
	res := run(t, 5*time.Second, "ping", "not a destination")

	if res.ExitCode == 0 {
		t.Fatalf("exit code = 0, want non-zero for an invalid destination (stdout=%s)", res.Stdout)
	}
	if !strings.Contains(res.Stderr, "invalid destination") {
		t.Errorf("stderr = %q, want it to mention the invalid destination", res.Stderr)
	}
}

// TestPing_WithoutPrivilegesFails documents (and pins) the behavior an
// unprivileged user actually sees: ping needs a raw ICMP socket, which
// needs root/CAP_NET_RAW. The --format json/yaml marshal path itself is
// already covered end-to-end by TestWatch_JSONFormat (same output.Print
// mechanism, no root required), so it isn't re-tested here.
func TestPing_WithoutPrivilegesFails(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: raw ICMP sockets are permitted, nothing to assert here")
	}

	res := run(t, 5*time.Second, "ping", "example.com")

	if res.ExitCode == 0 {
		t.Fatalf("exit code = 0, want non-zero without root/CAP_NET_RAW (stdout=%s)", res.Stdout)
	}
	if !strings.Contains(res.Stderr, "needs root/CAP_NET_RAW") {
		t.Errorf("stderr = %q, want a root/CAP_NET_RAW hint", res.Stderr)
	}
}
