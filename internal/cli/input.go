package cli

import (
	"bufio"
	"strings"

	"github.com/spf13/cobra"
)

// PipeInput reads a command's input the way a Unix filter would: args
// joined by a space if given, otherwise cmd's stdin — read and handed
// to onLine one line at a time. Line-by-line matters: buffering the
// whole stream before producing anything (e.g. via io.ReadAll) means a
// slow or open-ended source (tail -f, an interactive terminal, a
// long-running upstream process) never produces output and the command
// never appears to progress, even though it will still exit correctly
// once the stream actually closes. Reading line-by-line instead means
// output appears as each line arrives, exactly like cat/grep/sed do.
func PipeInput(cmd *cobra.Command, args []string, onLine func(line string) error) error {
	if text := strings.Join(args, " "); text != "" {
		return onLine(text)
	}

	scanner := bufio.NewScanner(cmd.InOrStdin())
	for scanner.Scan() {
		if err := onLine(scanner.Text()); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// CollectLines reads every line of stdin input (or the single
// args-joined line, if given) into a slice before returning, unlike
// PipeInput, which hands each line to a callback as it arrives. Use
// this when a caller must produce one complete document — e.g. a JSON
// array — that can't be closed until every line is known; it trades
// PipeInput's "never wait on an open-ended stream" property for that.
func CollectLines(cmd *cobra.Command, args []string) ([]string, error) {
	var lines []string
	err := PipeInput(cmd, args, func(line string) error {
		lines = append(lines, line)
		return nil
	})
	return lines, err
}
