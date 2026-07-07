// Package tests holds black-box, end-to-end tests for the xli binary.
// Unlike unit tests, these build the real binary and run it as an
// actual OS subprocess, so they exercise real argument parsing, real
// exit codes, and real signal handling (SIGINT/SIGTERM) — things an
// in-process cobra.Command.Execute() call can't verify.
//
// Some tests need real network access (DNS resolution, HTTP) or root/
// CAP_NET_RAW (raw ICMP sockets); those either use conditions that hold
// without privileges (a non-resolving hostname for a fast, deterministic
// "down" case) or skip themselves when run unprivileged.
package tests

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

var binPath string

func TestMain(m *testing.M) {
	os.Exit(buildAndRun(m))
}

// buildAndRun builds the xli binary once for the whole package, then
// runs the tests, cleaning up the temp build directory on the way out.
func buildAndRun(m *testing.M) int {
	dir, err := os.MkdirTemp("", "xli-e2e-*")
	if err != nil {
		fmt.Fprintln(os.Stderr, "tests: create temp dir:", err)
		return 1
	}
	defer os.RemoveAll(dir)

	binPath = filepath.Join(dir, "xli")
	build := exec.Command("go", "build", "-o", binPath, "github.com/arashrasoulzadeh/xli")
	build.Stdout = os.Stderr
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "tests: build xli binary:", err)
		return 1
	}

	return m.Run()
}
