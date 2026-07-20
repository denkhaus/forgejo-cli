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

// PinCmd returns the issue pin command group.
func PinCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Pin,
		Usage: "Pin or unpin an issue",
		Commands: []*cli.Command{
			pinSetCmd(),
			pinClearCmd(),
		},
	}
}

func pinSetCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Set,
		Usage:     "Pin an issue",
		ArgsUsage: "<issue-number>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    pinSetAction,
	}
}

func pinClearCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Clear,
		Aliases:   []string{"unpin"},
		Usage:     "Unpin an issue",
		ArgsUsage: "<issue-number>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    pinClearAction,
	}
}

func pinSetAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return doPin(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, true)
}

func pinClearAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return doPin(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, false)
}

// doPin performs the pin or unpin operation.
func doPin(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, pin bool) error {
	if pin {
		if err := forgejoSvc.PinIssue(owner, repo, index); err != nil {
			outputSvc.PrintError(err)
			return err
		}
	} else {
		if err := forgejoSvc.UnpinIssue(owner, repo, index); err != nil {
			outputSvc.PrintError(err)
			return err
		}
	}

	verb := "Pinned"
	if !pin {
		verb = "Unpinned"
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("%s issue #%d", verb, index))
}
