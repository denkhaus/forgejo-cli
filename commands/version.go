package commands

import (
	"context"
	"fmt"
	"os"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/urfave/cli/v3"
)

// VersionCmd returns the version command.
func VersionCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.Version,
		Usage:   "Show the forgejo-cli version",
		Aliases: []string{"v"},
		Action: func(_ context.Context, cmd *cli.Command) error {
			//nolint:errcheck // version output - nothing to do on error
			fmt.Fprintf(os.Stdout, "forgejo-cli version %s\n", cmd.Root().Version)
			return nil
		},
	}
}
