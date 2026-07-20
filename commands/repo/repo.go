// Package repo provides repository-related CLI commands for forgejo-cli.
package repo

import (
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/urfave/cli/v3"
)

// Command returns the repo command with all subcommands.
func Command() *cli.Command {
	return &cli.Command{
		Name:    constants.Repo,
		Usage:   "Manage repositories",
		Aliases: []string{"repository"},
		Commands: []*cli.Command{
			ViewCmd(),
			ListCmd(),
			SearchCmd(),
			CreateCmd(),
			DeleteCmd(),
			LabelsCmd(),
			CollaboratorsCmd(),
			TopicsCmd(),
			NotesCmd(),
			MirrorSyncCmd(),
		},
	}
}
