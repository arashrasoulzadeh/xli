package cli

import "github.com/spf13/cobra"

// NewLeafCmd builds a no-argument leaf command: the shape every plain
// "info" command shares (os name/version/full, hardware cpu/ram/hard/
// devices/full) — just a Use, a Short description, and a RunE, with
// SilenceUsage set so a RunE error doesn't also dump usage text.
func NewLeafCmd(use, short string, run func(cmd *cobra.Command, args []string) error) *cobra.Command {
	return &cobra.Command{
		Use:          use,
		Short:        short,
		SilenceUsage: true,
		RunE:         run,
	}
}
