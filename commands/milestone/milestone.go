// Package milestone provides milestone-related CLI commands for forgejo-cli.
package milestone

import (
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// Command returns the milestone command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:    constants.Milestone,
		Aliases: []string{"ms"},
		Usage:   "Manage milestones",
		Commands: []*cli.Command{
			ListCmd(),
			ViewCmd(),
			IssuesCmd(),
			CreateCmd(),
			UpdateCmd(),
			DeleteCmd(),
		},
	}
}

// resolveMilestoneID resolves a milestone id-or-name argument to a numeric ID.
func resolveMilestoneID(svc shared.ForgejoService, owner, repo, idOrName string) (int64, error) {
	if id, err := shared.ParseIndex(idOrName); err == nil {
		return id, nil
	}
	m, err := svc.GetMilestoneByName(owner, repo, idOrName)
	if err != nil {
		return 0, err
	}
	return m.ID, nil
}

// applyOutput applies --output/--fields/--color from the command to the output service.
func applyOutput(cmd *cli.Command, outputSvc output.OutputService) {
	outputSvc.SetFormat(output.Format(cmd.String("output")))
	outputSvc.SetFields(output.ParseFields(cmd.String("fields")))
	if cmd.IsSet("color") {
		outputSvc.SetColorMode(cmd.String("color"))
	}
}
