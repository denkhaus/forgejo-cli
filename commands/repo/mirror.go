package repo

import (
	"context"

	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// MirrorSyncCmd returns the repo mirror-sync command.
func MirrorSyncCmd() *cli.Command {
	return &cli.Command{
		Name:   "mirror-sync",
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

	if err := forgejoSvc.MirrorSync(cmdCtx.Owner, cmdCtx.Repo); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess("Mirror sync queued")
}
