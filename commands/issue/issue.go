// Package issue provides issue-related CLI commands for forgejo-cli.
package issue

import (
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/urfave/cli/v3"
)

// Command returns the issue command with all subcommands.
func Command() *cli.Command {
	return &cli.Command{
		Name:    constants.Issue,
		Usage:   "Manage issues",
		Aliases: []string{"i"},
		Commands: []*cli.Command{
			ListCmd(),
			ViewCmd(),
			CreateCmd(),
			UpdateCmd(),
			CloseCmd(),
			ReopenCmd(),
			CommentCmd(),
			LabelCmd(),
			DepsCmd(),
			ReadyCmd(),
			AssigneesCmd(),
			MilestoneCmd(),
			DeadlineCmd(),
			PinCmd(),
			LockCmd(),
			UnlockCmd(),
			BulkCmd(),
		},
	}
}
