// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import (
	"fmt"
	"os"

	"github.com/urfave/cli/v3"
)

// LogIgnoredError logs errors that are intentionally ignored (e.g., output formatting errors).
// This provides debug visibility without breaking the main flow.
// Use instead of blank identifier (_) when the error is recoverable or expected.
func LogIgnoredError(format string, args ...any) {
	// Output to stderr so it doesn't interfere with normal stdout output
	_, _ = fmt.Fprintf(os.Stderr, "[DEBUG] "+format+"\n", args...)
}

// LogAndExit logs an error and exits with a non-zero status code.
// This is useful for command-line errors where we want to provide feedback and exit.
func LogAndExit(err error, message string) {
	if message == "" {
		message = err.Error()
		LogIgnoredError("exiting with error: %s", message)
	} else {
		LogIgnoredError("exiting with error: %v", err)
	}
	os.Exit(1)
}

// HandleExitError handles errors that should result in CLI exit.
// It prints the error and returns a cli.Exit error.
func HandleExitError(err error, message string) error {
	if err != nil {
		LogIgnoredError("error: %v", err)
		if message == "" {
			message = err.Error()
		}
	}
	return cli.Exit(message, 1)
}
