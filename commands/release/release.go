// Package release provides release-related CLI commands for forgejo-cli.
package release

import (
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/urfave/cli/v3"
)

// Command returns the release command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:    constants.Release,
		Aliases: []string{"rel"},
		Usage:   "Manage releases",
		Commands: []*cli.Command{
			ListCmd(),
			ViewCmd(),
			CreateCmd(),
			UpdateCmd(),
			DeleteCmd(),
			AssetsCmd(),
		},
	}
}
