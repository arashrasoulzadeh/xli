package hardware

import (
	"fmt"
	"time"

	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/arashrasoulzadeh/xli/internal/output"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/spf13/cobra"
)

const usageSampleWindow = 300 * time.Millisecond

// NewCPUCmd builds the "hardware cpu" command.
func NewCPUCmd() *cobra.Command {
	return cli.NewLeafCmd("cpu", "print CPU information", func(cmd *cobra.Command, _ []string) error {
		return output.Run(cmd, loadCPU)
	})
}

// cpuResult is hardware cpu's "main function response".
type cpuResult struct {
	ModelName    string  `json:"model_name" yaml:"model_name"`
	LogicalCores int     `json:"logical_cores" yaml:"logical_cores"`
	MHz          float64 `json:"mhz" yaml:"mhz"`
	UsagePercent float64 `json:"usage_percent" yaml:"usage_percent"`
}

func (r cpuResult) String() string {
	return fmt.Sprintf("cpu: %s, %d logical cores, %.0fMHz, %.1f%% used", r.ModelName, r.LogicalCores, r.MHz, r.UsagePercent)
}

// Bars satisfies output.ProgressSource: usage is already a 0-100 value.
func (r cpuResult) Bars() []output.Bar {
	return []output.Bar{{Label: "CPU", Value: r.UsagePercent, Max: 100}}
}

// loadCPU gathers CPU info; shared by NewCPUCmd and NewFullCmd so the
// aggregate "full" report doesn't duplicate this logic.
func loadCPU() (cpuResult, error) {
	infos, err := cpu.Info()
	if err != nil {
		return cpuResult{}, err
	}

	cores, err := cpu.Counts(true)
	if err != nil {
		return cpuResult{}, err
	}

	// percpu=false: gopsutil aggregates every core into one overall
	// utilization percentage (confirmed empirically — e.g. an 8-core
	// spread of 52/50/45/22/12/6/2/0% aggregates to 25%, not any single
	// core's reading), so this is already an all-cores figure.
	overall, err := cpu.Percent(usageSampleWindow, false)
	if err != nil {
		return cpuResult{}, err
	}

	result := cpuResult{LogicalCores: cores}
	if len(infos) > 0 {
		result.ModelName = infos[0].ModelName
		result.MHz = averageMHz(infos)
	}
	if len(overall) > 0 {
		result.UsagePercent = overall[0]
	}
	return result, nil
}

// averageMHz averages the clock speed across every entry cpu.Info
// returns. Some platforms (Linux, via /proc/cpuinfo) report one entry
// per logical core, whose frequencies can differ (turbo boost,
// heterogeneous performance/efficiency cores); others (macOS) report a
// single combined entry. Averaging gives a representative all-cores
// figure either way, instead of only the first entry's.
func averageMHz(infos []cpu.InfoStat) float64 {
	var total float64
	for _, info := range infos {
		total += info.Mhz
	}
	return total / float64(len(infos))
}
