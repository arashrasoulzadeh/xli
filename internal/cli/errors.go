package cli

import "fmt"

// InvalidArg formats a consistent error for a positional argument that
// failed validation, e.g. InvalidArg("destination", args[0], err).
func InvalidArg(name, value string, cause error) error {
	return fmt.Errorf("invalid %s %q: %w", name, value, cause)
}
