// Package release provides release-related CLI commands for forgejo-cli.
package release

import (
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/urfave/cli/v3"
)

// Command returns the release command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:    "release",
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

// applyOutput applies --output/--fields/--color from the command to the output service.
func applyOutput(cmd *cli.Command, outputSvc output.OutputService) {
	outputSvc.SetFormat(output.Format(cmd.String("output")))
	outputSvc.SetFields(output.ParseFields(cmd.String("fields")))
	if cmd.IsSet("color") {
		outputSvc.SetColorMode(cmd.String("color"))
	}
}
