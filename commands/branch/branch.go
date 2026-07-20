// Package branch provides branch-related CLI commands for forgejo-cli.
package branch

import (
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/urfave/cli/v3"
)

// Command returns the branch command with all subcommands.
func Command() *cli.Command {
	return &cli.Command{
		Name:    constants.Branch,
		Usage:   "Manage branches",
		Aliases: []string{"br"},
		Commands: []*cli.Command{
			ListCmd(),
			CreateCmd(),
			DeleteCmd(),
			ProtectCmd(),
			UnprotectCmd(),
		},
	}
}
