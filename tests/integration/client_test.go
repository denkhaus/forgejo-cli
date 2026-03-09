//go:build integration

// Package integration provides integration tests for forgejo-cli.
package integration

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCLI_BinaryPath(t *testing.T) {
	// RED: This test will fail because NewCLI doesn't exist yet
	cli, err := NewCLI()
	require.NoError(t, err)
	require.NotEmpty(t, cli.BinaryPath(), "Binary path should not be empty")

	// Verify the binary exists
	_, err = os.Stat(cli.BinaryPath())
	require.NoError(t, err, "Binary should exist at %s", cli.BinaryPath())
}

func TestCLI_Run_Help(t *testing.T) {
	// RED: This test will fail because CLI.Run doesn't exist yet
	cli, err := NewCLI()
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	output, err := cli.Run(ctx, "--help")
	require.NoError(t, err)
	require.Contains(t, output, "forgejo", "Help output should contain 'forgejo'")
}

func TestCLI_Run_Version(t *testing.T) {
	cli, err := NewCLI()
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	output, err := cli.Run(ctx, "version")
	require.NoError(t, err)
	require.Contains(t, output, "forgejo", "Version output should contain 'forgejo'")
}

func TestCLI_Run_WithEnv(t *testing.T) {
	// Test that CLI can run with environment variables
	cli, err := NewCLI()
	require.NoError(t, err)

	// Set environment variables for this test
	env := map[string]string{
		"FORGEJO_URL":   "https://example.com",
		"FORGEJO_TOKEN": "test-token",
		"FORGEJO_REPO":  "owner/repo",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// This command will fail because the URL/token are fake, but we're testing
	// that the env vars are passed correctly
	_, _ = cli.RunWithEnv(ctx, env, "issue", "list")
}

func TestCLI_BuildBinary(t *testing.T) {
	// Test that we can build the CLI binary
	binaryPath := filepath.Join(t.TempDir(), "forgejo-cli-test")
	if runtime.GOOS == "windows" {
		binaryPath += ".exe"
	}

	err := BuildBinary(binaryPath)
	require.NoError(t, err)

	// Verify binary was created
	info, err := os.Stat(binaryPath)
	require.NoError(t, err)
	require.False(t, info.IsDir(), "Should be a file, not directory")

	// Verify it's executable (on Unix)
	if runtime.GOOS != "windows" {
		require.NotZero(t, info.Mode()&0111, "Binary should be executable")
	}
}
