// Package repo provides repository-related CLI commands for forgejo-cli.
package repo

import (
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"
)

// Command returns the repo command with all subcommands.
func Command() *cli.Command {
	return &cli.Command{
		Name:    "repo",
		Usage:   "Manage repositories",
		Aliases: []string{"repository"},
		Commands: []*cli.Command{
			ViewCmd(),
			ListCmd(),
			CreateCmd(),
		},
	}
}

// ParseRef parses a repository reference in owner/repo format.
func ParseRef(ref string) (owner, repo string, err error) {
	parts := strings.Split(ref, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repository format: %s (expected owner/repo)", ref)
	}
	return parts[0], parts[1], nil
}
