// Package branch provides branch-related CLI commands for forgejo-cli.
package branch

import (
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"
)

// Command returns the branch command with all subcommands.
func Command() *cli.Command {
	return &cli.Command{
		Name:    "branch",
		Usage:   "Manage branches",
		Aliases: []string{"br"},
		Commands: []*cli.Command{
			ListCmd(),
			CreateCmd(),
			DeleteCmd(),
		},
	}
}

// parseRepoRef parses a repository reference in owner/repo format.
func parseRepoRef(ref string) (owner, repo string, err error) {
	parts := strings.Split(ref, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repository format: %s (expected owner/repo)", ref)
	}
	return parts[0], parts[1], nil
}
