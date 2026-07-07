// Package env reads configuration from environment variables with typed
// fallbacks. Every key is looked up as XLI_<key>, per twelve-factor:
// config that varies between deploys (log verbosity, timeouts, ...)
// lives in the environment, not hardcoded in the binary.
package env

import (
	"os"
	"time"
)

const prefix = "XLI_"

// String returns XLI_<key>, or fallback if it's unset or empty.
func String(key, fallback string) string {
	if v := os.Getenv(prefix + key); v != "" {
		return v
	}
	return fallback
}

// Duration returns XLI_<key> parsed as a time.Duration, or fallback if
// it's unset, empty, or not a valid duration.
func Duration(key string, fallback time.Duration) time.Duration {
	v, err := time.ParseDuration(os.Getenv(prefix + key))
	if err != nil {
		return fallback
	}
	return v
}
