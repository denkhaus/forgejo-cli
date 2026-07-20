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

// UpdateCmd returns the milestone update command.
func UpdateCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Update,
		Aliases:   []string{"edit"},
		Usage:     "Update a milestone",
		ArgsUsage: "<milestone-id-or-name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "title", Usage: "New title"},
			&cli.StringFlag{Name: "description", Usage: "New description"},
			&cli.StringFlag{Name: "state", Usage: "New state (open or closed)"},
			&cli.StringFlag{Name: "due", Usage: "New due date (YYYY-MM-DD or RFC3339)"},
		},
		Action: updateAction,
	}
}

func updateAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("milestone id or name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	id, err := resolveMilestoneID(forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First())
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	opts := forgejo_sdk.EditMilestoneOption{}
	changed := false
	if cmd.IsSet("title") {
		opts.Title = cmd.String("title")
		changed = true
	}
	if cmd.IsSet("description") {
		desc := cmd.String("description")
		opts.Description = &desc
		changed = true
	}
	if cmd.IsSet("state") {
		state := models.StateType(cmd.String("state"))
		opts.State = &state
		changed = true
	}
	if cmd.IsSet("due") {
		due, derr := shared.ParseDate(cmd.String("due"))
		if derr != nil {
			return cli.Exit(derr.Error(), 1)
		}
		opts.Deadline = &due
		changed = true
	}
	if !changed {
		return cli.Exit("no changes specified (use --title, --description, --state, or --due)", 1)
	}

	return performUpdateMilestone(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, id, opts)
}

// performUpdateMilestone updates a milestone by ID.
func performUpdateMilestone(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, id int64, opts forgejo_sdk.EditMilestoneOption) error {
	m, err := forgejoSvc.UpdateMilestone(owner, repo, id, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(m)
}

// performUpdateMilestoneByName resolves a name to ID and updates the milestone.
func performUpdateMilestoneByName(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, name string, opts forgejo_sdk.EditMilestoneOption) error {
	m, err := forgejoSvc.GetMilestoneByName(owner, repo, name)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return performUpdateMilestone(outputSvc, forgejoSvc, owner, repo, m.ID, opts)
}
