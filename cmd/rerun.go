package cmd

import (
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	everyFlagName      = "every"
	everyFlagShorthand = "w"
	everyDefaultMS     = 1000
)

// registerEveryFlag adds the global --every/-w flag: re-run the
// resolved command on an interval, clearing the terminal each time
// (like watch(1)). Off by default; passing -w with no value uses
// everyDefaultMS.
//
// Because the value is optional, pflag can't safely treat a following
// bare number as this flag's value (same limitation as e.g. "ls
// --color[=WHEN]"): "-w 300" leaves 300 as an ignored positional
// argument and the interval stays at everyDefaultMS. An explicit value
// needs "=": -w=300 or --every=300. The help text says so explicitly
// so this isn't a silent footgun.
func registerEveryFlag(root *cobra.Command) {
	root.PersistentFlags().IntP(everyFlagName, everyFlagShorthand, 0,
		fmt.Sprintf("re-run the command every <n>ms, clearing the terminal (like watch(1)). "+
			"Bare -w means %dms; a custom value needs '=' (-w=300 or --every=300), not a space", everyDefaultMS))
	root.PersistentFlags().Lookup(everyFlagName).NoOptDefVal = strconv.Itoa(everyDefaultMS)
}

// detectEvery scans raw CLI args for --every/-w without resolving the
// full command tree — doing that properly would require knowing which
// subcommand's own flags are in play, which isn't decided yet at this
// point. A dedicated FlagSet that tolerates unknown flags needs none of
// that: it only cares about this one persistent value.
func detectEvery(args []string) (interval time.Duration, enabled bool) {
	fs := pflag.NewFlagSet("xli-every-detect", pflag.ContinueOnError)
	fs.ParseErrorsWhitelist = pflag.ParseErrorsAllowlist{UnknownFlags: true}
	fs.Usage = func() {}
	fs.SetOutput(io.Discard)

	ms := fs.IntP(everyFlagName, everyFlagShorthand, 0, "")
	fs.Lookup(everyFlagName).NoOptDefVal = strconv.Itoa(everyDefaultMS)

	if err := fs.Parse(args); err != nil {
		// A malformed value (e.g. "-w abc") isn't "unknown" and isn't
		// whitelisted, so Parse fails here. Treat that as "not enabled"
		// and let the real, single execution below surface the proper
		// pflag error and exit code.
		return 0, false
	}

	return time.Duration(*ms) * time.Millisecond, fs.Changed(everyFlagName)
}
