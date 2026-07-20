package repo

import (
	"context"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// MirrorSyncCmd returns the repo mirror-sync command.
func MirrorSyncCmd() *cli.Command {
	return &cli.Command{
		Name:   constants.MirrorSync,
		Usage:  "Queue a mirrored repository for synchronization",
		Flags:  []cli.Flag{shared.RepoFlag},
		Action: mirrorSyncAction,
	}
}

func mirrorSyncAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performMirrorSync(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo)
}

// performMirrorSync queues a mirrored repository for synchronization.
func performMirrorSync(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string) error {
	if err := forgejoSvc.MirrorSync(owner, repo); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess("Mirror sync queued")
}
