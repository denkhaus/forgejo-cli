package milestone

import (
	"context"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ViewCmd returns the milestone view command.
func ViewCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.View,
		Aliases:   []string{"v"},
		Usage:     "View a milestone",
		ArgsUsage: "<milestone-id-or-name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
		},
		Action: viewAction,
	}
}

func viewAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("milestone id or name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performViewMilestone(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First())
}

// performViewMilestone fetches and prints a milestone by ID or name.
func performViewMilestone(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, idOrName string) error {
	if id, perr := shared.ParseIndex(idOrName); perr == nil {
		milestone, gerr := forgejoSvc.GetMilestone(owner, repo, id)
		if gerr != nil {
			outputSvc.PrintError(gerr)
			return cli.Exit("", 1)
		}
		return outputSvc.Print(milestone)
	}

	milestone, gerr := forgejoSvc.GetMilestoneByName(owner, repo, idOrName)
	if gerr != nil {
		outputSvc.PrintError(gerr)
		return cli.Exit("", 1)
	}
	return outputSvc.Print(milestone)
}
