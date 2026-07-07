package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

// ShowNestedCommands overrides root's own help listing so that a group
// command with subcommands (e.g. "os", "hardware" — nested rather than
// flat, because both have a "full" subcommand and flattening them would
// collide) shows those subcommands inline, one level deep, instead of
// root's help stopping at the group's own name. Every other command's
// --help is untouched: only root's own listing is replaced, delegating
// to cobra's normal rendering for everything else (including "os
// --help", which still shows just os's own subcommands as usual).
func ShowNestedCommands(root *cobra.Command) {
	defaultHelp := root.HelpFunc() // cobra's default, generic over whatever command it's given

	root.SetHelpFunc(func(c *cobra.Command, args []string) {
		if c != root {
			defaultHelp(c, args)
			return
		}
		renderRootHelp(root, root.OutOrStdout())
	})
}

// entry is one line in the expanded command listing: a command's own
// line, or one of its subcommands' lines (prefixed with the parent's
// name) — e.g. "os" followed by "os name", "os version", "os full".
type entry struct {
	path  string
	short string
}

func renderRootHelp(root *cobra.Command, w io.Writer) {
	usage := root.Long
	if usage == "" {
		usage = root.Short
	}
	if usage != "" {
		fmt.Fprintln(w, strings.TrimRight(usage, " \t\n"))
		fmt.Fprintln(w)
	}

	fmt.Fprint(w, "Usage:")
	if root.Runnable() {
		fmt.Fprintf(w, "\n  %s", root.UseLine())
	}
	if root.HasAvailableSubCommands() {
		fmt.Fprintf(w, "\n  %s [command]", root.CommandPath())
	}

	if root.HasAvailableSubCommands() {
		cmds := root.Commands()
		width := listingWidth(cmds)

		if len(root.Groups()) == 0 {
			fmt.Fprint(w, "\n\nAvailable Commands:")
			writeEntries(w, expand(cmds, ""), width)
		} else {
			for _, group := range root.Groups() {
				fmt.Fprintf(w, "\n\n%s", group.Title)
				writeEntries(w, expand(cmds, group.ID), width)
			}
			if !root.AllChildCommandsHaveGroup() {
				fmt.Fprint(w, "\n\nAdditional Commands:")
				writeEntries(w, expand(cmds, ""), width)
			}
		}
	}

	if root.HasAvailableLocalFlags() {
		fmt.Fprintf(w, "\n\nFlags:\n%s", strings.TrimRight(root.LocalFlags().FlagUsages(), " \t\n"))
	}
	if root.HasAvailableInheritedFlags() {
		fmt.Fprintf(w, "\n\nGlobal Flags:\n%s", strings.TrimRight(root.InheritedFlags().FlagUsages(), " \t\n"))
	}
	if root.HasAvailableSubCommands() {
		fmt.Fprintf(w, "\n\nUse \"%s [command] --help\" for more information about a command.\n", root.CommandPath())
	} else {
		fmt.Fprintln(w)
	}
}

// expand returns the listing entries for cmds in groupID (root's own
// commands are already flat, one level; ungrouped is groupID ""): each
// available command's own entry, immediately followed by its own
// available subcommands' entries. This project's command tree only
// ever nests one level deep (a group command's own leaf subcommands),
// so one level of expansion is all "all subcommands" needs here.
func expand(cmds []*cobra.Command, groupID string) []entry {
	var entries []entry
	for _, c := range cmds {
		if c.GroupID != groupID || !isListed(c) {
			continue
		}
		entries = append(entries, entry{path: c.Name(), short: c.Short})
		for _, sub := range c.Commands() {
			if isListed(sub) {
				entries = append(entries, entry{path: c.Name() + " " + sub.Name(), short: sub.Short})
			}
		}
	}
	return entries
}

func isListed(c *cobra.Command) bool {
	return c.IsAvailableCommand() || c.Name() == "help"
}

// listingWidth is the column every entry's short description aligns to,
// computed across every group (including ungrouped) so the whole
// listing lines up consistently, not just within one group.
func listingWidth(cmds []*cobra.Command) int {
	const minWidth = 11 // cobra's own minimum (minNamePadding)
	width := minWidth

	groupIDs := map[string]bool{"": true}
	for _, c := range cmds {
		groupIDs[c.GroupID] = true
	}
	for groupID := range groupIDs {
		for _, e := range expand(cmds, groupID) {
			if n := len(e.path) + 1; n > width {
				width = n
			}
		}
	}
	return width
}

func writeEntries(w io.Writer, entries []entry, width int) {
	for _, e := range entries {
		fmt.Fprintf(w, "\n  %-*s %s", width, e.path, e.short)
	}
}
