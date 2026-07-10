package milestone

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ListCmd returns the milestone list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Aliases: []string{"ls"},
		Usage:   "List milestones in a repository",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.FieldsFlag,
			shared.ColorFlag,
			shared.AllFlag,
			&cli.StringFlag{
				Name:  "state",
				Usage: "Filter by state (open, closed, all)",
				Value: "all",
			},
		},
		Action: listAction,
	}
}

func listAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	applyOutput(cmd, outputSvc)

	ms, err := forgejoSvc.ListMilestones(cmdCtx.Owner, cmdCtx.Repo, forgejo_sdk.ListMilestoneOption{
		State: models.StateType(cmd.String("state")),
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintMilestones(ms)
}
