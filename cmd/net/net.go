// Package net holds all network-related CLI commands (watch, and any
// future probing/monitoring commands). Commands are registered flat on
// the root command but categorized under Group in its help output.
package net

import "github.com/spf13/cobra"

// Group categorizes this package's commands under a "Network Commands:"
// heading in the root command's help output.
var Group = &cobra.Group{ID: "net", Title: "Network Commands:"}

// Commands returns every command belonging to the net group. Adding a
// new network command only requires appending it here.
func Commands() []*cobra.Command {
	return []*cobra.Command{
		NewWatchCmd(),
		NewPingCmd(),
	}
}
