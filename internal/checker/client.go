// Package checker checks whether a destination (URL or IP) is reachable
// and can measure ICMP round-trip latency to it. It is a standalone
// helper: any command can build a Checker and call Check, independent
// of how (or whether) it's being polled on a schedule.
package checker

import (
	"context"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Status is the result of a single reachability check.
type Status struct {
	Up bool
}

// Checker checks the current status of a target (URL or IP). Different
// implementations use different strategies (HTTP, ICMP); which one runs
// for a given target is decided by composition (see FallbackChecker),
// not by a special case inside a single method. Adding a new strategy
// (e.g. a TCP port check) means writing a new Checker, not editing an
// existing one.
type Checker interface {
	Check(ctx context.Context, target string) (Status, error)
}

// NewDefault returns the Checker "watch"/"ping" use day to day: an HTTP
// check, falling back to an OS ping for bare IPs that don't answer over
// HTTP (routers, resolvers, VPN endpoints with no web server).
func NewDefault(timeout time.Duration) Checker {
	return FallbackChecker{
		Primary:  HTTPChecker{Client: http.Client{Timeout: timeout}},
		Fallback: ICMPChecker{Timeout: 2 * time.Second},
	}
}

// HTTPChecker checks reachability with a GET request. A response with
// status < 500 counts as up; a transport-level error (refused, no
// route, timeout, ...) counts as down, not a Checker error.
type HTTPChecker struct {
	Client http.Client
}

func (c HTTPChecker) Check(ctx context.Context, target string) (Status, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, withScheme(target), nil)
	if err != nil {
		return Status{}, err
	}

	resp, err := c.Client.Do(req)
	if err != nil {
		return Status{Up: false}, nil
	}
	defer resp.Body.Close()
	return Status{Up: resp.StatusCode < 500}, nil
}

func withScheme(target string) string {
	if strings.Contains(target, "://") {
		return target
	}
	return "https://" + target
}

// ICMPChecker checks reachability by shelling out to the OS "ping"
// binary, which works unprivileged — unlike Ping (in icmp.go), which
// opens a raw ICMP socket and needs root/CAP_NET_RAW.
type ICMPChecker struct {
	Timeout time.Duration
}

func (c ICMPChecker) Check(ctx context.Context, target string) (Status, error) {
	count, deadline := "-c", "1"
	if runtime.GOOS == "windows" {
		count, deadline = "-n", "1"
	}

	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "ping", count, deadline, target)
	return Status{Up: cmd.Run() == nil}, nil
}

// FallbackChecker tries Primary; if the target is a bare IP and Primary
// reports it down, it retries with Fallback. This is the natural
// extension point for "no HTTP server, but still alive" targets,
// replacing what used to be a special case inside a single IsUp method.
type FallbackChecker struct {
	Primary  Checker
	Fallback Checker
}

func (c FallbackChecker) Check(ctx context.Context, target string) (Status, error) {
	status, err := c.Primary.Check(ctx, target)
	if err != nil {
		return status, err
	}
	if !status.Up && net.ParseIP(target) != nil {
		return c.Fallback.Check(ctx, target)
	}
	return status, nil
}
