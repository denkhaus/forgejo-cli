// Package pr provides pull request-related CLI commands for forgejo-cli.
package pr

import (
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/urfave/cli/v3"
)

// Command returns the pr command with all subcommands.
func Command() *cli.Command {
	return &cli.Command{
		Name:    constants.Pr,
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
			UpdateCmd(),
			CommitsCmd(),
			FilesCmd(),
			ReviewsCmd(),
			ReviewCmd(),
		},
	}
}
