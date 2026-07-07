// Package output renders a command's result in whatever format the
// global --format flag selects. Each command builds its own concrete
// result type — the "main function response" — and only has to satisfy
// Result (fmt.Stringer); Printer decides how to render it, so no command
// hand-rolls its own plain/json switch.
package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// FlagName is the global, persistent flag every command inherits from
// root (registered once in cmd/root.go).
const FlagName = "format"

// ProgressFlagName is a global, persistent boolean shorthand for
// --format=progress — the common case of "just show me the bars"
// without spelling out --format.
const ProgressFlagName = "progress"

// Format selects how a Result is rendered.
type Format string

const (
	Plain    Format = "plain"
	JSON     Format = "json"
	YAML     Format = "yaml"
	Progress Format = "progress"
)

// ParseFormat validates a raw --format value.
func ParseFormat(raw string) (Format, error) {
	switch f := Format(raw); f {
	case Plain, JSON, YAML, Progress:
		return f, nil
	default:
		return "", fmt.Errorf("unknown output format %q (want %q, %q, %q, or %q)", raw, Plain, JSON, YAML, Progress)
	}
}

// FromCommand reads the global --format flag, or Progress if the
// --progress shorthand is set (which wins over --format if both are
// given). It works from any command because cobra merges a persistent
// flag into every descendant's Flags() once Execute resolves the
// command tree.
func FromCommand(cmd *cobra.Command) (Format, error) {
	if useProgress, _ := cmd.Flags().GetBool(ProgressFlagName); useProgress {
		return Progress, nil
	}
	raw, _ := cmd.Flags().GetString(FlagName)
	return ParseFormat(raw)
}

// Result is what a command's "main" function returns for rendering: its
// own struct, marshaled via its own json/yaml tags for the JSON/YAML
// formats, plus a plain-text rendering via the standard fmt.Stringer
// interface.
type Result interface {
	fmt.Stringer
}

// Printer renders Results to w in a fixed Format. Which concrete
// Printer behavior runs — plain text or JSON — is entirely set by the
// Format it was built with.
type Printer struct {
	w      io.Writer
	format Format
}

// NewPrinter builds a Printer that writes to w in format.
func NewPrinter(w io.Writer, format Format) *Printer {
	return &Printer{w: w, format: format}
}

// Print marshals r according to the Printer's Format — the same
// concrete result struct drives every format, so a command that
// implements Result gets plain/json/yaml for free.
func (p *Printer) Print(r Result) error {
	switch p.format {
	case JSON:
		return json.NewEncoder(p.w).Encode(r)
	case YAML:
		b, err := yaml.Marshal(r)
		if err != nil {
			return err
		}
		_, err = p.w.Write(b)
		return err
	case Progress:
		src, ok := r.(ProgressSource)
		if !ok {
			return fmt.Errorf("this command has no progress bars to show; use --format=%s|%s|%s", Plain, JSON, YAML)
		}
		return renderGrid(p.w, src.Bars())
	default:
		_, err := fmt.Fprintln(p.w, r.String())
		return err
	}
}

// Print resolves the global --format flag from cmd and renders r to
// cmd.OutOrStdout() accordingly — the one call a command's RunE actually
// needs, folding FromCommand + NewPrinter + Print together.
func Print(cmd *cobra.Command, r Result) error {
	format, err := FromCommand(cmd)
	if err != nil {
		return err
	}
	return NewPrinter(cmd.OutOrStdout(), format).Print(r)
}

// Run adapts a (Result, error)-producing loader into a full RunE body:
// call load, bail out on error, otherwise Print the result. Every plain
// info command (os name/version/full, hardware cpu/ram/hard/devices/
// full, ping) reduces to this one line.
func Run[T Result](cmd *cobra.Command, load func() (T, error)) error {
	result, err := load()
	if err != nil {
		return err
	}
	return Print(cmd, result)
}
