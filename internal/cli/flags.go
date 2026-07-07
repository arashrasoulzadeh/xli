package cli

import (
	"time"

	"github.com/spf13/cobra"
)

// Bool, Duration, String, and Int64 read a flag previously registered
// on cmd. They centralize the (value, err) discard that cobra requires
// for already-defined flags, so every command reads flags the same way
// and there's a single place to change that behavior later.

func Bool(cmd *cobra.Command, name string) bool {
	v, _ := cmd.Flags().GetBool(name)
	return v
}

func Duration(cmd *cobra.Command, name string) time.Duration {
	v, _ := cmd.Flags().GetDuration(name)
	return v
}

func String(cmd *cobra.Command, name string) string {
	v, _ := cmd.Flags().GetString(name)
	return v
}

func Int64(cmd *cobra.Command, name string) int64 {
	v, _ := cmd.Flags().GetInt64(name)
	return v
}

func Int(cmd *cobra.Command, name string) int {
	v, _ := cmd.Flags().GetInt(name)
	return v
}
