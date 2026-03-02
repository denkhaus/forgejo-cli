// Package shared provides common utilities for forgejo-cli commands.
package shared

import (
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"
)

// ParseRepoRef parses a repository reference in owner/repo format.
func ParseRepoRef(ref string) (owner, repo string, err error) {
	parts := strings.Split(ref, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repository format: %s (expected owner/repo)", ref)
	}
	return parts[0], parts[1], nil
}

// RepoFlag returns the common --repo flag definition.
var RepoFlag = &cli.StringFlag{
	Name:    "repo",
	Usage:   "Repository in owner/repo format",
	Sources: cli.EnvVars("FORGEJO_REPO"),
}
