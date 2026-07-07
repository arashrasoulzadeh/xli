package hardware

import (
	"fmt"
	"strings"

	"github.com/arashrasoulzadeh/xli/internal/cli"
	"github.com/arashrasoulzadeh/xli/internal/output"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/spf13/cobra"
)

// NewDevicesCmd builds the "hardware devices" command (mounted storage
// devices/partitions).
func NewDevicesCmd() *cobra.Command {
	return cli.NewLeafCmd("devices", "list mounted storage devices", func(cmd *cobra.Command, _ []string) error {
		return output.Run(cmd, loadDevices)
	})
}

// deviceEntry describes one mounted partition.
type deviceEntry struct {
	Device     string `json:"device" yaml:"device"`
	Mountpoint string `json:"mountpoint" yaml:"mountpoint"`
	Fstype     string `json:"fstype" yaml:"fstype"`
}

// devicesResult is hardware devices' "main function response": a named
// slice satisfies output.Result the same way a struct does — it only
// needs String(), and json/yaml marshal a slice natively.
type devicesResult []deviceEntry

func (r devicesResult) String() string {
	if len(r) == 0 {
		return "no devices found"
	}
	lines := make([]string, len(r))
	for i, d := range r {
		lines[i] = fmt.Sprintf("%s -> %s (%s)", d.Device, d.Mountpoint, d.Fstype)
	}
	return strings.Join(lines, "\n")
}

// loadDevices gathers mounted partitions; shared by NewDevicesCmd and
// NewFullCmd.
func loadDevices() (devicesResult, error) {
	partitions, err := disk.Partitions(false)
	if err != nil {
		return nil, err
	}

	result := make(devicesResult, len(partitions))
	for i, p := range partitions {
		result[i] = deviceEntry{Device: p.Device, Mountpoint: p.Mountpoint, Fstype: p.Fstype}
	}
	return result, nil
}
