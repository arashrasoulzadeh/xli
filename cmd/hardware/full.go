package hardware

import (
	"fmt"

	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/arashrasoulzadeh/xli/internal/output"
	"github.com/spf13/cobra"
)

// NewFullCmd builds the "hardware full" command: cpu, ram, hard, and
// devices combined into one report.
func NewFullCmd() *cobra.Command {
	return cli.NewLeafCmd("full", "print full hardware information (cpu, ram, storage, devices)", func(cmd *cobra.Command, _ []string) error {
		return output.Run(cmd, loadFull)
	})
}

// fullResult is hardware full's "main function response": the same
// result types the individual commands use, combined into one struct.
type fullResult struct {
	CPU     cpuResult     `json:"cpu" yaml:"cpu"`
	RAM     ramResult     `json:"ram" yaml:"ram"`
	Disk    diskResult    `json:"disk" yaml:"disk"`
	Devices devicesResult `json:"devices" yaml:"devices"`
}

func (r fullResult) String() string {
	return fmt.Sprintf("%s\n%s\n%s\n%s", r.CPU, r.RAM, r.Disk, r.Devices)
}

// Bars satisfies output.ProgressSource by combining each component's own
// bars — CPU, RAM, and Disk each contribute one, Devices contributes
// none (a partition list isn't a single bounded value). Three bars lay
// out as a 2-by-2 grid (CPU/RAM on row one, Disk alone on row two).
func (r fullResult) Bars() []output.Bar {
	bars := r.CPU.Bars()
	bars = append(bars, r.RAM.Bars()...)
	bars = append(bars, r.Disk.Bars()...)
	return bars
}

// loadFull gathers every hardware.load* result into one struct, reusing
// each command's own loader instead of duplicating any gathering logic.
func loadFull() (fullResult, error) {
	cpuInfo, err := loadCPU()
	if err != nil {
		return fullResult{}, err
	}
	ramInfo, err := loadRAM()
	if err != nil {
		return fullResult{}, err
	}
	diskInfo, err := loadDisk()
	if err != nil {
		return fullResult{}, err
	}
	devices, err := loadDevices()
	if err != nil {
		return fullResult{}, err
	}
	return fullResult{CPU: cpuInfo, RAM: ramInfo, Disk: diskInfo, Devices: devices}, nil
}
