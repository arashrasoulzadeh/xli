package cmd

import (
	"context"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/arashrasoulzadeh/xli/cmd/hardware"
	"github.com/arashrasoulzadeh/xli/cmd/net"
	"github.com/arashrasoulzadeh/xli/cmd/osinfo"
	"github.com/arashrasoulzadeh/xli/cmd/pipe"
	"github.com/arashrasoulzadeh/xli/cmd/security"
	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/arashrasoulzadeh/xli/internal/output"
	"github.com/arashrasoulzadeh/xli/internal/rerun"
	"github.com/spf13/cobra"
)

// NewRootCmd builds the root command and wires up every command group.
// Registering a new group is a single AddCommand call here; no existing
// group ever needs to change to accommodate a new one.
func NewRootCmd() *cobra.Command {
	root := cli.NewGroupCommand(
		"xli",
		"xli CLI",
		`xli
A collection of useful command-line tools, organized into command groups. Run with --help to explore.`,
	)

	// Global and persistent: every command renders its result the same
	// way, through internal/output, so --format lives in one place
	// instead of being redeclared per command.
	root.PersistentFlags().String(output.FlagName, string(output.Plain), "output format: plain|json|yaml|progress")
	root.PersistentFlags().Bool(output.ProgressFlagName, false,
		"shorthand for --format=progress: render bounded metrics (e.g. hardware cpu/ram/hard/full) as a grid of progress bars")
	registerEveryFlag(root)

	cli.RegisterGroup(root, net.Group, net.Commands()...)
	cli.RegisterGroup(root, pipe.Group, pipe.Commands()...)
	cli.RegisterGroup(root, security.Group, security.Commands()...)
	cli.RegisterGroup(root, osinfo.Group, osinfo.NewCommand())
	cli.RegisterGroup(root, hardware.Group, hardware.NewCommand())

	// os/hardware are nested (not flat, like net) since both have a
	// "full" subcommand that would collide if flattened. This makes
	// root's own help listing show their subcommands inline too,
	// instead of stopping at "os"/"hardware".
	cli.ShowNestedCommands(root)

	return root
}

// Execute runs the root command once, unless --every/-w requests
// watch(1)-style repetition, in which case it builds and runs a fresh
// command tree on that interval — clearing the terminal each time —
// until SIGINT/SIGTERM. It is called once by main.main().
func Execute() {
	args := os.Args[1:]

	interval, repeat := detectEvery(args)
	if !repeat {
		if err := NewRootCmd().Execute(); err != nil {
			os.Exit(1)
		}
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	rerun.Run(ctx, os.Stdout, interval, func(out io.Writer) {
		root := NewRootCmd()
		root.SetArgs(args)
		root.SetOut(out)
		root.SetErr(out)
		_ = root.Execute() // cobra already reports the error; keep looping like watch(1)
	})
}
