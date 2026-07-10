package milestone

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// DeleteCmd returns the milestone delete command.
func DeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      "delete",
		Aliases:   []string{"rm"},
		Usage:     "Delete a milestone",
		ArgsUsage: "<milestone-id-or-name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
		},
		Action: deleteAction,
	}
}

func deleteAction(ctx context.Context, cmd *cli.Command) error {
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

	if err := forgejoSvc.DeleteMilestone(cmdCtx.Owner, cmdCtx.Repo, id); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted milestone %d", id))
}
