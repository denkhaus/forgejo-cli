//go:build integration

package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestMain isolates the forgejo-cli config for the whole integration process.
// FORGEJO_CONFIG redirects config read+write (login/logout) to a temp file so the
// suite never clobbers the user's real ~/.config/forgejo-cli/config.yaml (#40).
// CLI.RunWithEnv builds cmd.Env from os.Environ(), so the process-level override
// propagates to every spawned CLI subprocess.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "forgejo-cli-itest-config-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "integration TestMain: mkdir temp: %v\n", err)
		os.Exit(1)
	}
	if err := os.Setenv("FORGEJO_CONFIG", filepath.Join(dir, "config.yaml")); err != nil {
		fmt.Fprintf(os.Stderr, "integration TestMain: setenv FORGEJO_CONFIG: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()

	// Explicit cleanup: os.Exit skips defers.
	os.RemoveAll(dir)
	os.Exit(code)
}
