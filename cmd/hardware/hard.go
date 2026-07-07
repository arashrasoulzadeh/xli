package hardware

import (
	"fmt"
	"runtime"

	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/arashrasoulzadeh/xli/internal/output"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/spf13/cobra"
)

// NewHardCmd builds the "hardware hard" command (storage usage).
func NewHardCmd() *cobra.Command {
	return cli.NewLeafCmd("hard", "print storage (hard drive) usage", func(cmd *cobra.Command, _ []string) error {
		return output.Run(cmd, loadDisk)
	})
}

const bytesPerGB = 1024 * 1024 * 1024

// diskResult is hardware hard's "main function response".
type diskResult struct {
	Path        string  `json:"path" yaml:"path"`
	TotalGB     float64 `json:"total_gb" yaml:"total_gb"`
	UsedGB      float64 `json:"used_gb" yaml:"used_gb"`
	FreeGB      float64 `json:"free_gb" yaml:"free_gb"`
	UsedPercent float64 `json:"used_percent" yaml:"used_percent"`
}

func (r diskResult) String() string {
	return fmt.Sprintf("disk %s: %.1fGB used / %.1fGB total (%.1f%%)", r.Path, r.UsedGB, r.TotalGB, r.UsedPercent)
}

// Bars satisfies output.ProgressSource: usage is already a 0-100 value.
func (r diskResult) Bars() []output.Bar {
	return []output.Bar{{Label: "Disk", Value: r.UsedPercent, Max: 100}}
}

// rootPath is the filesystem root gopsutil should report usage for.
func rootPath() string {
	if runtime.GOOS == "windows" {
		return `C:\`
	}
	return "/"
}

// loadDisk gathers root-filesystem usage; shared by NewHardCmd and
// NewFullCmd.
func loadDisk() (diskResult, error) {
	path := rootPath()
	usage, err := disk.Usage(path)
	if err != nil {
		return diskResult{}, err
	}
	return diskResult{
		Path:        path,
		TotalGB:     float64(usage.Total) / bytesPerGB,
		UsedGB:      float64(usage.Used) / bytesPerGB,
		FreeGB:      float64(usage.Free) / bytesPerGB,
		UsedPercent: usage.UsedPercent,
	}, nil
}
