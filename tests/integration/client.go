//go:build integration

// Package integration provides integration tests for forgejo-cli.
package integration

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
)

// CLI wraps the forgejo-cli binary for integration testing.
type CLI struct {
	binaryPath string
	env        map[string]string
}

var (
	binaryOnce     sync.Once
	cachedBinary   string
	binaryBuildErr error
)

// NewCLI creates a new CLI wrapper.
// It builds the CLI binary if needed and returns a wrapper for executing commands.
func NewCLI() (*CLI, error) {
	binaryPath, err := ensureBinary()
	if err != nil {
		return nil, fmt.Errorf("ensuring binary: %w", err)
	}

	return &CLI{
		binaryPath: binaryPath,
		env:        make(map[string]string),
	}, nil
}

// BinaryPath returns the path to the CLI binary.
func (c *CLI) BinaryPath() string {
	return c.binaryPath
}

// Run executes the CLI with the given arguments.
func (c *CLI) Run(ctx context.Context, args ...string) (string, error) {
	return c.RunWithEnv(ctx, nil, args...)
}

// RunWithEnv executes the CLI with the given arguments and environment variables.
func (c *CLI) RunWithEnv(ctx context.Context, env map[string]string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, c.binaryPath, args...)

	// Build command environment
	cmd.Env = os.Environ()
	for k, v := range c.env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}
	for k, v := range env {
		cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", k, v))
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String()

	if err != nil {
		// Include stderr in error for debugging
		if stderr.Len() > 0 {
			return output, fmt.Errorf("CLI error: %w\nstderr: %s", err, stderr.String())
		}
		return output, fmt.Errorf("CLI error: %w", err)
	}

	return output, nil
}

// SetEnv sets a default environment variable for all subsequent runs.
func (c *CLI) SetEnv(key, value string) {
	c.env[key] = value
}

// ensureBinary ensures the CLI binary is built and cached.
// Returns the path to the binary.
func ensureBinary() (string, error) {
	binaryOnce.Do(func() {
		// Find project root by looking for go.mod
		projectRoot, err := findProjectRoot()
		if err != nil {
			binaryBuildErr = fmt.Errorf("finding project root: %w", err)
			return
		}

		// Build to a temp directory
		tmpDir, err := os.MkdirTemp("", "forgejo-cli-build-*")
		if err != nil {
			binaryBuildErr = fmt.Errorf("creating temp dir: %w", err)
			return
		}

		binaryPath := filepath.Join(tmpDir, "forgejo-cli")
		if runtime.GOOS == "windows" {
			binaryPath += ".exe"
		}

		// Build the binary from project root
		cmd := exec.Command("go", "build", "-o", binaryPath, "./cmd/forgejo")
		cmd.Dir = projectRoot
		output, err := cmd.CombinedOutput()
		if err != nil {
			binaryBuildErr = fmt.Errorf("building binary: %w\noutput: %s", err, string(output))
			return
		}

		cachedBinary = binaryPath
	})

	return cachedBinary, binaryBuildErr
}

// findProjectRoot finds the project root by looking for go.mod.
func findProjectRoot() (string, error) {
	// Start from current directory
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("getting working directory: %w", err)
	}

	// Walk up looking for go.mod
	for {
		goModPath := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(goModPath); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached root without finding go.mod
			// Fall back to using runtime to find the source file location
			_, file, _, ok := runtime.Caller(0)
			if !ok {
				return "", fmt.Errorf("could not find project root: no go.mod found")
			}
			// file is this source file, walk up to find go.mod
			dir = filepath.Dir(file)
			for i := 0; i < 10; i++ {
				goModPath := filepath.Join(dir, "go.mod")
				if _, err := os.Stat(goModPath); err == nil {
					return dir, nil
				}
				dir = filepath.Dir(dir)
			}
			return "", fmt.Errorf("could not find project root: no go.mod found")
		}
		dir = parent
	}
}

// BuildBinary builds the CLI binary at the specified path.
func BuildBinary(path string) error {
	projectRoot, err := findProjectRoot()
	if err != nil {
		return err
	}
	cmd := exec.Command("go", "build", "-o", path, "./cmd/forgejo")
	cmd.Dir = projectRoot
	return cmd.Run()
}
