package commands

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

// VersionCmd returns the version command.
func VersionCmd() *cli.Command {
	return &cli.Command{
		Name:    "version",
		Usage:   "Show the forgejo-cli version",
		Aliases: []string{"v"},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Printf("forgejo-cli version %s\n", cmd.Root().Version)
			return nil
		},
	}
}
