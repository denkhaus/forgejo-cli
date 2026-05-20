package shared

import (
	"os"
)

// SafeClose safely closes a file descriptor and logs any errors.
// Use instead of _ = file.Close()
func SafeClose(file *os.File) {
	if file == nil {
		return
	}
	if err := file.Close(); err != nil {
		LogIgnoredError("failed to close file: %v", err)
	}
}

// SafePrint handles errors from Print operations gracefully.
// Use instead of _ = outputSvc.Print(data)
func SafePrint(printFunc func() error) {
	if err := printFunc(); err != nil {
		LogIgnoredError("failed to print output: %v", err)
	}
}
