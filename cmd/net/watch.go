package net

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/arashrasoulzadeh/xli/internal/checker"
	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/arashrasoulzadeh/xli/internal/output"
	"github.com/arashrasoulzadeh/xli/internal/report"
	"github.com/arashrasoulzadeh/xli/internal/watch"
	"github.com/spf13/cobra"
)

// NewWatchCmd builds the "watch" command, which polls a URL/IP on an
// interval and reports state transitions (up/down), rendered per the
// global --format flag.
func NewWatchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:          "watch [url/ip]",
		Short:        "watch a url/ip",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE:         runWatch,
	}

	cmd.Flags().Bool("exit-on-fail", true, "exit the process if the website/ip check fails")
	cmd.Flags().Bool("keep-saying-online", false, "report every check while up, instead of only on state change")
	cmd.Flags().Duration("interval", defaultInterval, "polling interval between checks")

	return cmd
}

// watchResult is watch's "main function response" for a single reported
// check: it satisfies output.Result the same way pingResult does, so it
// gets plain/json/yaml for free from the same Printer.
type watchResult struct {
	Destination string `json:"destination" yaml:"destination"`
	Up          bool   `json:"up" yaml:"up"`
}

func (r watchResult) String() string {
	if r.Up {
		return fmt.Sprintf("%s is up", r.Destination)
	}
	return fmt.Sprintf("%s is down", r.Destination)
}

// runWatch is the only place that decides what "watch" actually checks
// (a checker.Checker against dest) and what happens on each result. The
// generic watch.Watcher engine below just polls Check and calls OnCheck —
// it has no idea it's watching a network destination.
func runWatch(cmd *cobra.Command, args []string) error {
	dest, err := checker.NormalizeDest(args[0])
	if err != nil {
		return cli.InvalidArg("destination", args[0], err)
	}

	format, err := output.FromCommand(cmd)
	if err != nil {
		return err
	}

	exitOnFail := cli.Bool(cmd, "exit-on-fail")
	keepSayingOnline := cli.Bool(cmd, "keep-saying-online")
	interval := cli.Duration(cmd, "interval")

	// Built before the Watcher so its Check closure can capture it: an
	// in-flight HTTP/ping check is now canceled the instant SIGINT/SIGTERM
	// arrives, instead of blocking up to the full probe timeout before the
	// loop even notices (twelve-factor disposability).
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	chk := checker.NewDefault(defaultProbeTimeout)
	tracker := report.NewStateTracker(keepSayingOnline)
	printer := output.NewPrinter(cmd.OutOrStdout(), format)

	w := &watch.Watcher{
		Check: func() bool {
			status, err := chk.Check(ctx, dest)
			return err == nil && status.Up
		},
		OnCheck: func(up bool) error {
			if ctx.Err() != nil {
				// Shutting down: a check that was aborted mid-flight by
				// the signal above would otherwise be misreported as
				// "down". Let Watcher.Run's own ctx.Done() case (the
				// very next loop iteration) handle the clean exit.
				return nil
			}
			if tracker.ShouldReport(up) {
				if err := printer.Print(watchResult{Destination: dest, Up: up}); err != nil {
					return err
				}
			}
			if !up && exitOnFail {
				return fmt.Errorf("%s is down", dest)
			}
			return nil
		},
	}

	return w.Run(ctx, interval)
}
