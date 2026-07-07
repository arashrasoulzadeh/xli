package osinfo

import (
	"fmt"

	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/arashrasoulzadeh/xli/internal/output"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/spf13/cobra"
)

// NewVersionCmd builds the "os version" command.
func NewVersionCmd() *cobra.Command {
	return cli.NewLeafCmd("version", "print the operating system version", func(cmd *cobra.Command, _ []string) error {
		return output.Run(cmd, loadVersion)
	})
}

// versionResult is os version's "main function response".
type versionResult struct {
	PlatformVersion string `json:"platform_version" yaml:"platform_version"`
	KernelVersion   string `json:"kernel_version" yaml:"kernel_version"`
	KernelArch      string `json:"kernel_arch" yaml:"kernel_arch"`
}

func (r versionResult) String() string {
	return fmt.Sprintf("%s (kernel %s, %s)", r.PlatformVersion, r.KernelVersion, r.KernelArch)
}

func loadVersion() (versionResult, error) {
	info, err := host.Info()
	if err != nil {
		return versionResult{}, err
	}
	return versionResult{
		PlatformVersion: info.PlatformVersion,
		KernelVersion:   info.KernelVersion,
		KernelArch:      info.KernelArch,
	}, nil
}
