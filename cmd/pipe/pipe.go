// Package pipe holds commands meant to be used in shell pipelines
// (echo, and any future passthrough/transform commands). Commands are
// registered flat on the root command but categorized under Group in
// its help output, the same convention cmd/net uses.
package pipe

import "github.com/spf13/cobra"

// Group categorizes this package's commands under a "Pipe Commands:"
// heading in the root command's help output.
var Group = &cobra.Group{ID: "pipe", Title: "Pipe Commands:"}

// Commands returns every command belonging to the pipe group. Adding a
// new pipe command only requires appending it here.
func Commands() []*cobra.Command {
	return []*cobra.Command{
		NewEchoCmd(),
	}
}
