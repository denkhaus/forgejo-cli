// Package config provides configuration-related CLI commands for forgejo-cli.
package config

import (
	"github.com/urfave/cli/v3"
)

// Command returns the config command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:  "config",
		Usage: "Manage forgejo-cli configuration",
		Commands: []*cli.Command{
			showCmd(),
			testCmd(),
		},
	}
}
