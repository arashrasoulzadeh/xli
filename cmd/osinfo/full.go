package osinfo

import (
	"fmt"

	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/arashrasoulzadeh/xli/internal/output"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/spf13/cobra"
)

// NewFullCmd builds the "os full" command.
func NewFullCmd() *cobra.Command {
	return cli.NewLeafCmd("full", "print full operating system information", func(cmd *cobra.Command, _ []string) error {
		return output.Run(cmd, loadFull)
	})
}

// fullResult is os full's "main function response": every field host.Info
// reports, in one place.
type fullResult struct {
	Hostname             string `json:"hostname" yaml:"hostname"`
	OS                   string `json:"os" yaml:"os"`
	Platform             string `json:"platform" yaml:"platform"`
	PlatformFamily       string `json:"platform_family" yaml:"platform_family"`
	PlatformVersion      string `json:"platform_version" yaml:"platform_version"`
	KernelVersion        string `json:"kernel_version" yaml:"kernel_version"`
	KernelArch           string `json:"kernel_arch" yaml:"kernel_arch"`
	VirtualizationSystem string `json:"virtualization_system,omitempty" yaml:"virtualization_system,omitempty"`
	UptimeSeconds        uint64 `json:"uptime_seconds" yaml:"uptime_seconds"`
	BootTime             uint64 `json:"boot_time" yaml:"boot_time"`
	Processes            uint64 `json:"processes" yaml:"processes"`
}

func (r fullResult) String() string {
	return fmt.Sprintf(
		"hostname: %s\nos: %s\nplatform: %s (%s)\nversion: %s\nkernel: %s (%s)\nuptime: %ds\nprocesses: %d",
		r.Hostname, r.OS, r.Platform, r.PlatformFamily, r.PlatformVersion,
		r.KernelVersion, r.KernelArch, r.UptimeSeconds, r.Processes,
	)
}

func loadFull() (fullResult, error) {
	info, err := host.Info()
	if err != nil {
		return fullResult{}, err
	}
	return fullResult{
		Hostname:             info.Hostname,
		OS:                   info.OS,
		Platform:             info.Platform,
		PlatformFamily:       info.PlatformFamily,
		PlatformVersion:      info.PlatformVersion,
		KernelVersion:        info.KernelVersion,
		KernelArch:           info.KernelArch,
		VirtualizationSystem: info.VirtualizationSystem,
		UptimeSeconds:        info.Uptime,
		BootTime:             info.BootTime,
		Processes:            info.Procs,
	}, nil
}
