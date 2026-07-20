package release

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// DeleteCmd returns the release delete command.
func DeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Delete,
		Aliases:   []string{"rm"},
		Usage:     "Delete a release by its numeric ID",
		ArgsUsage: "<release-id>",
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
		return cli.Exit("release ID is required", 1)
	}

	id, err := shared.ParseIndex(cmd.Args().First())
	if err != nil {
		return cli.Exit("invalid release ID: "+err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performDeleteRelease(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, id)
}

// performDeleteRelease deletes a release by ID.
func performDeleteRelease(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, id int64) error {
	if err := forgejoSvc.DeleteRelease(owner, repo, id); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted release %d", id))
}
