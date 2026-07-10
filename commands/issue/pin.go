package issue

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// PinCmd returns the issue pin command group.
func PinCmd() *cli.Command {
	return &cli.Command{
		Name:  "pin",
		Usage: "Pin or unpin an issue",
		Commands: []*cli.Command{
			pinSetCmd(),
			pinClearCmd(),
		},
	}
}

func pinSetCmd() *cli.Command {
	return &cli.Command{
		Name:      "set",
		Usage:     "Pin an issue",
		ArgsUsage: "<issue-number>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    pinSetAction,
	}
}

func pinClearCmd() *cli.Command {
	return &cli.Command{
		Name:      "clear",
		Aliases:   []string{"unpin"},
		Usage:     "Unpin an issue",
		ArgsUsage: "<issue-number>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    pinClearAction,
	}
}

func pinSetAction(ctx context.Context, cmd *cli.Command) error {
	return applyPinAction(ctx, cmd, true, func(svc shared.ForgejoService, owner, repo string, index int64) error {
		return svc.PinIssue(owner, repo, index)
	})
}

func pinClearAction(ctx context.Context, cmd *cli.Command) error {
	return applyPinAction(ctx, cmd, false, func(svc shared.ForgejoService, owner, repo string, index int64) error {
		return svc.UnpinIssue(owner, repo, index)
	})
}

func applyPinAction(ctx context.Context, cmd *cli.Command, pin bool, op func(shared.ForgejoService, string, string, int64) error) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := op(forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	verb := "Pinned"
	if !pin {
		verb = "Unpinned"
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("%s issue #%d", verb, cmdCtx.Index))
}
