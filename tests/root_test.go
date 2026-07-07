package tests

import "testing"

func TestRoot_NoArgsShowsSubcommands(t *testing.T) {
	assertHelpListsCommands(t, nil, []string{"watch", "ping", "echo", "os", "hardware"})
}

// TestRoot_HelpExpandsNestedGroups checks that os/hardware — nested
// rather than flat, since both have a "full" subcommand that would
// collide if flattened — still show their own subcommands inline in
// root's help, not just the group's own name.
func TestRoot_HelpExpandsNestedGroups(t *testing.T) {
	assertHelpListsCommands(t, nil, []string{
		"os name", "os version", "os full",
		"hardware cpu", "hardware ram", "hardware hard", "hardware devices", "hardware full",
	})
}
