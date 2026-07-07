package net

import (
	"time"

	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/arashrasoulzadeh/xli/internal/output"
	"github.com/arashrasoulzadeh/xli/internal/checker"
	"github.com/spf13/cobra"
)

// NewPingCmd builds the "ping" command, which sends a single ICMP echo
// to a URL/IP and reports the round-trip latency, rendered per the
// global --format flag.
func NewPingCmd() *cobra.Command {
	return &cobra.Command{
		Use:          "ping [url/ip]",
		Short:        "ping a url/ip",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE:         runPing,
	}
}

// pingResult is ping's "main function response": a plain struct that
// satisfies output.Result. It carries its own json/yaml tags, so
// output.Printer can marshal it to any format without ping knowing which
// one was requested.
type pingResult struct {
	Destination string        `json:"destination" yaml:"destination"`
	Latency     time.Duration `json:"-" yaml:"-"`
	LatencyMS   int64         `json:"latency_ms" yaml:"latency_ms"`
}

func (r pingResult) String() string { return r.Latency.String() }

func runPing(cmd *cobra.Command, args []string) error {
	dest, err := checker.NormalizeDest(args[0])
	if err != nil {
		return cli.InvalidArg("destination", args[0], err)
	}

	return output.Run(cmd, func() (pingResult, error) {
		latency, err := checker.Ping(dest)
		if err != nil {
			return pingResult{}, err
		}
		return pingResult{Destination: dest, Latency: latency, LatencyMS: latency.Milliseconds()}, nil
	})
}
