// Package hardware implements the "hardware" command group (cpu, ram,
// hard, devices, full).
package hardware

import (
	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/spf13/cobra"
)

// Group categorizes the "hardware" command under a "Hardware Commands:"
// heading in the root command's help output.
var Group = &cobra.Group{ID: "hardware", Title: "Hardware Commands:"}

// NewCommand builds the "hardware" command: a pure namespace whose
// subcommands report on CPU, RAM, storage, and devices. Adding a new
// hardware subcommand only requires appending it here.
func NewCommand() *cobra.Command {
	cmd := cli.NewGroupCommand("hardware", "hardware information", `Report on CPU, RAM, storage, and devices.`)

	cmd.AddCommand(NewCPUCmd())
	cmd.AddCommand(NewRAMCmd())
	cmd.AddCommand(NewHardCmd())
	cmd.AddCommand(NewDevicesCmd())
	cmd.AddCommand(NewFullCmd())

	return cmd
}
