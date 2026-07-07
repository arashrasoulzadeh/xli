// Package security holds security-related commands (totp, and any
// future auth/crypto utilities). Commands are registered flat on the
// root command but categorized under Group in its help output, the
// same convention cmd/net and cmd/pipe use.
package security

import "github.com/spf13/cobra"

// Group categorizes this package's commands under a "Security
// Commands:" heading in the root command's help output.
var Group = &cobra.Group{ID: "security", Title: "Security Commands:"}

// Commands returns every command belonging to the security group.
// Adding a new security command only requires appending it here.
func Commands() []*cobra.Command {
	return []*cobra.Command{
		NewTOTPCmd(),
	}
}
