// Package pr provides pull request-related CLI commands for forgejo-cli.
package pr

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/urfave/cli/v3"
)

// Command returns the pr command with all subcommands.
func Command() *cli.Command {
	return &cli.Command{
		Name:    "pr",
		Usage:   "Manage pull requests",
		Aliases: []string{"pull"},
		Commands: []*cli.Command{
			ListCmd(),
			ViewCmd(),
			CreateCmd(),
			MergeCmd(),
			CloseCmd(),
			CommentCmd(),
			LabelCmd(),
		},
	}
}

// parseIndex parses a PR index from a string.
func parseIndex(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

// parseRepoRef parses a repository reference in owner/repo format.
func parseRepoRef(ref string) (owner, repo string, err error) {
	parts := strings.Split(ref, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repository format: %s (expected owner/repo)", ref)
	}
	return parts[0], parts[1], nil
}
