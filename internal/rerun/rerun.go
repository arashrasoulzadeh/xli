// Package rerun repeatedly executes a function on a fixed interval,
// clearing the terminal before each run, until ctx is canceled — the
// watch(1)-style behavior behind xli's global --every/-w flag.
//
// Unlike internal/watch.Watcher, a run that fails doesn't stop the
// loop: watch(1) keeps re-displaying the command's (possibly failing)
// output every interval, and only a real interrupt (SIGINT/SIGTERM, via
// ctx) ends it. That's a different continuation contract than the
// network watch command's "stop on down", so this is its own small
// loop rather than a forced reuse of that engine.
package rerun

import (
	"bytes"
	"context"
	"io"
	"time"
)

// clearSequence positions the cursor at the top-left, clears the
// visible screen, and clears scrollback (ANSI/VT100) — the same
// mechanism terminal tools like watch(1) and htop use.
const clearSequence = "\x1b[H\x1b[2J\x1b[3J"

// Run calls fn (rendering into a buffer, not w directly) immediately,
// then again every interval, until ctx is canceled. Each cycle only
// touches w once fn's output is fully ready — writing "clear, then new
// content" as a single flush — so a slow fn (e.g. one that samples CPU
// usage for a few hundred ms before printing anything) never leaves the
// terminal sitting on a blank screen: what would otherwise be a visible
// flash/flicker between the clear and the redraw.
func Run(ctx context.Context, w io.Writer, interval time.Duration, fn func(out io.Writer)) {
	tick := func() {
		var buf bytes.Buffer
		fn(&buf)

		io.WriteString(w, clearSequence)
		buf.WriteTo(w)
	}

	tick()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			tick()
		}
	}
}
