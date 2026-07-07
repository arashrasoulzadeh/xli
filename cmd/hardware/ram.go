package hardware

import (
	"fmt"

	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/arashrasoulzadeh/xli/internal/output"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/spf13/cobra"
)

// NewRAMCmd builds the "hardware ram" command.
func NewRAMCmd() *cobra.Command {
	return cli.NewLeafCmd("ram", "print RAM information", func(cmd *cobra.Command, _ []string) error {
		return output.Run(cmd, loadRAM)
	})
}

const bytesPerMB = 1024 * 1024

// ramResult is hardware ram's "main function response".
type ramResult struct {
	TotalMB     uint64  `json:"total_mb" yaml:"total_mb"`
	UsedMB      uint64  `json:"used_mb" yaml:"used_mb"`
	FreeMB      uint64  `json:"free_mb" yaml:"free_mb"`
	UsedPercent float64 `json:"used_percent" yaml:"used_percent"`
}

func (r ramResult) String() string {
	return fmt.Sprintf("ram: %dMB used / %dMB total (%.1f%%)", r.UsedMB, r.TotalMB, r.UsedPercent)
}

// Bars satisfies output.ProgressSource: usage is already a 0-100 value.
func (r ramResult) Bars() []output.Bar {
	return []output.Bar{{Label: "RAM", Value: r.UsedPercent, Max: 100}}
}

// loadRAM gathers RAM info; shared by NewRAMCmd and NewFullCmd.
func loadRAM() (ramResult, error) {
	vm, err := mem.VirtualMemory()
	if err != nil {
		return ramResult{}, err
	}
	return ramResult{
		TotalMB:     vm.Total / bytesPerMB,
		UsedMB:      vm.Used / bytesPerMB,
		FreeMB:      vm.Free / bytesPerMB,
		UsedPercent: vm.UsedPercent,
	}, nil
}
