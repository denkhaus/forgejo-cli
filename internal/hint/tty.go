package hint

import (
	"os"
)

// IsInteractive returns true if stdout is connected to a terminal.
// Returns false when output is piped or redirected.
func IsInteractive() bool {
	fileInfo, _ := os.Stdout.Stat()
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}
