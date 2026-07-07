package pipe

import (
	"fmt"
	"strings"

	"github.com/arashrasoulzadeh/xli/internal/ansi"
	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/arashrasoulzadeh/xli/internal/output"
	"github.com/spf13/cobra"
)

// NewEchoCmd builds the "echo" command: prints its arguments, or — with
// none given — each line read from stdin, optionally colored (solid or
// a gradient). It doubles as a pipe passthrough, e.g.
// `tail -f app.log | xli echo --color red`.
func NewEchoCmd() *cobra.Command {
	cmd := cli.NewLeafCmd("echo [text]", "echo the given text (or stdin), optionally colored", runEcho)
	cmd.Flags().String("color", "", fmt.Sprintf(
		"wrap the plain-text output in an ANSI color (%s), or gradient between two as \"from,to\" (e.g. red,blue)",
		strings.Join(ansi.Names(), "|"),
	))
	return cmd
}

// echoResult is echo's "main function response" for a single line.
type echoResult struct {
	Text  string `json:"text" yaml:"text"`
	Color string `json:"color,omitempty" yaml:"color,omitempty"`
}

func (r echoResult) String() string { return ansi.Render(r.Color, r.Text) }

// echoResults is every line read from stdin, reported as one result.
// json/yaml need this: a valid document has to be one complete array,
// not one object per line (NDJSON) — which isn't parseable JSON under
// a normal single Decode/Unmarshal, defeating the point of --format
// json in the first place.
type echoResults []echoResult

func (r echoResults) String() string {
	lines := make([]string, len(r))
	for i, res := range r {
		lines[i] = res.String()
	}
	return strings.Join(lines, "\n")
}

func runEcho(cmd *cobra.Command, args []string) error {
	color := cli.String(cmd, "color")
	if err := ansi.ValidateSpec(color); err != nil {
		return cli.InvalidArg("color", color, err)
	}

	// A single value — from args, or stdin with exactly one line's
	// worth read at once — is always just one object, matching every
	// other command's convention (ping, os, hardware, ...).
	if text := strings.Join(args, " "); text != "" {
		return output.Print(cmd, echoResult{Text: text, Color: color})
	}

	format, err := output.FromCommand(cmd)
	if err != nil {
		return err
	}

	// json/yaml must each be one complete, valid document, which means
	// collecting every stdin line before rendering anything — the only
	// way to produce a syntactically closed array. Every other format
	// (plain, color/gradient, progress) is terminal-oriented, so it
	// streams line-by-line as input arrives instead: with an
	// open-ended source (tail -f, a slow producer), collecting first
	// would mean never producing output at all.
	if format == output.JSON || format == output.YAML {
		lines, err := cli.CollectLines(cmd, args)
		if err != nil {
			return err
		}
		results := make(echoResults, len(lines))
		for i, line := range lines {
			results[i] = echoResult{Text: line, Color: color}
		}
		return output.NewPrinter(cmd.OutOrStdout(), format).Print(results)
	}

	return cli.PipeInput(cmd, args, func(line string) error {
		return output.Print(cmd, echoResult{Text: line, Color: color})
	})
}
