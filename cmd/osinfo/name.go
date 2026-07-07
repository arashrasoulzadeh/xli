package osinfo

import (
	"fmt"

	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/arashrasoulzadeh/xli/internal/output"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/spf13/cobra"
)

// NewNameCmd builds the "os name" command.
func NewNameCmd() *cobra.Command {
	return cli.NewLeafCmd("name", "print the operating system name", func(cmd *cobra.Command, _ []string) error {
		return output.Run(cmd, loadName)
	})
}

// nameResult is os name's "main function response": a plain struct that
// satisfies output.Result.
type nameResult struct {
	OS       string `json:"os" yaml:"os"`             // runtime.GOOS-style: darwin, linux, windows
	Platform string `json:"platform" yaml:"platform"` // e.g. darwin, ubuntu, windows
}

func (r nameResult) String() string { return fmt.Sprintf("%s (%s)", r.Platform, r.OS) }

func loadName() (nameResult, error) {
	info, err := host.Info()
	if err != nil {
		return nameResult{}, err
	}
	return nameResult{OS: info.OS, Platform: info.Platform}, nil
}
