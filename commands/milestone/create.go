package milestone

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CreateCmd returns the milestone create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Create,
		Usage: "Create a milestone",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "title", Usage: "Milestone title", Required: true},
			&cli.StringFlag{Name: "description", Usage: "Milestone description"},
			&cli.StringFlag{Name: "state", Usage: "Initial state (open or closed)", Value: "open"},
			&cli.StringFlag{Name: "due", Usage: "Due date (YYYY-MM-DD or RFC3339)"},
		},
		Action: createAction,
	}
}

func createAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := forgejo_sdk.CreateMilestoneOption{
		Title:       cmd.String("title"),
		Description: cmd.String("description"),
		State:       models.StateType(cmd.String("state")),
	}
	if due, derr := shared.ParseDate(cmd.String("due")); derr != nil {
		return cli.Exit(derr.Error(), 1)
	} else if !due.IsZero() {
		opts.Deadline = &due
	}

	return performCreateMilestone(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, opts)
}

// performCreateMilestone creates a milestone on the given repository.
func performCreateMilestone(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, opts forgejo_sdk.CreateMilestoneOption) error {
	m, err := forgejoSvc.CreateMilestone(owner, repo, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(m)
}
