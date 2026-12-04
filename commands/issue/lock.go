package issue

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// LockCmd returns the issue conversation lock command. The server requires a
// lock reason (422 without one) and rejects re-locking a locked issue with
// 409 — both surface as CLI errors.
func LockCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Lock,
		Usage:     "Lock an issue's conversation (needs Forgejo 17+ on the server)",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "reason", Usage: "Why the conversation is locked (required)", Required: true},
		},
		Action: lockAction,
	}
}

func lockAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return doLock(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, cmd.String("reason"))
}

// doLock locks an issue's conversation with the given reason. Extracted for
// testing.
func doLock(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, reason string) error {
	if err := forgejoSvc.LockIssue(owner, repo, index, reason); err != nil {
		outputSvc.PrintError(err)
		return err
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Locked issue #%d", index))
}

// UnlockCmd returns the issue conversation unlock command.
func UnlockCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Unlock,
		Usage:     "Unlock a previously locked issue (needs Forgejo 17+ on the server)",
		ArgsUsage: "<issue-number>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    unlockAction,
	}
}

func unlockAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return doUnlock(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index)
}

// doUnlock unlocks an issue's conversation. Extracted for testing.
func doUnlock(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64) error {
	if err := forgejoSvc.UnlockIssue(owner, repo, index); err != nil {
		outputSvc.PrintError(err)
		return err
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Unlocked issue #%d", index))
}
