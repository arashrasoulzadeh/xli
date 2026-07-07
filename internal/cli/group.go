// Package cli holds small, dependency-free helpers shared by every CLI
// command/group, so each one doesn't need to reimplement the same
// boilerplate (grouping, flag access, error formatting).
package cli

import "github.com/spf13/cobra"

// NewGroupCommand builds a command whose sole purpose is to hold
// subcommands (e.g. the root command). Running it with no subcommand
// explicitly prints its own help — which lists the available commands —
// instead of silently doing nothing.
func NewGroupCommand(use, short, long string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Long:  long,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	return cmd
}

// RegisterGroup adds a help-output category (a cobra.Group) to root and
// attaches every given command to it. Commands stay flat and directly
// runnable (e.g. "xli watch"), but are shown under the group's heading
// in "xli --help". Adding a new command-group package is a single
// RegisterGroup call in root.go; no existing group changes.
func RegisterGroup(root *cobra.Command, group *cobra.Group, commands ...*cobra.Command) {
	root.AddGroup(group)
	for _, c := range commands {
		c.GroupID = group.ID
		root.AddCommand(c)
	}
}
