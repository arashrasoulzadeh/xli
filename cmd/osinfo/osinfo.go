// Package osinfo implements the "os" command group (name, version,
// full). It's named osinfo rather than os so its files can still import
// the stdlib "os" package without a clash.
package osinfo

import (
	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/spf13/cobra"
)

// Group categorizes the "os" command under an "OS Commands:" heading in
// the root command's help output.
var Group = &cobra.Group{ID: "os", Title: "OS Commands:"}

// NewCommand builds the "os" command: a pure namespace whose subcommands
// (name, version, full) report on the operating system. Adding a new
// os subcommand only requires appending it here.
func NewCommand() *cobra.Command {
	cmd := cli.NewGroupCommand("os", "operating system information", `Report on the operating system: name, version, or full details.`)

	cmd.AddCommand(NewNameCmd())
	cmd.AddCommand(NewVersionCmd())
	cmd.AddCommand(NewFullCmd())

	return cmd
}
