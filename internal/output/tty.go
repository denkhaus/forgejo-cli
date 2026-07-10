package output

import "os"

// isTerminal reports whether stdout is connected to a terminal.
// Used to gate colored output in "auto" mode.
func isTerminal() bool {
	fileInfo, _ := os.Stdout.Stat()
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}
