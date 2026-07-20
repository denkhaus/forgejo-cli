// Package config provides configuration-related CLI commands for forgejo-cli.
package config

import (
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/urfave/cli/v3"
)

// Command returns the config command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:  constants.Config,
		Usage: "Manage forgejo-cli configuration",
		Commands: []*cli.Command{
			showCmd(),
			testCmd(),
		},
	}
}
