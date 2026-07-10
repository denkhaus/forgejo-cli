package issue

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// DeadlineCmd returns the issue deadline command group.
func DeadlineCmd() *cli.Command {
	return &cli.Command{
		Name:  "deadline",
		Usage: "Set or clear an issue's due date",
		Commands: []*cli.Command{
			deadlineSetCmd(),
			deadlineClearCmd(),
		},
	}
}

func deadlineSetCmd() *cli.Command {
	return &cli.Command{
		Name:      "set",
		Usage:     "Set an issue's due date",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "due", Usage: "Due date (YYYY-MM-DD or RFC3339)", Required: true},
		},
		Action: deadlineSetAction,
	}
}

func deadlineClearCmd() *cli.Command {
	return &cli.Command{
		Name:      "clear",
		Usage:     "Clear an issue's due date",
		ArgsUsage: "<issue-number>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    deadlineClearAction,
	}
}

func deadlineSetAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	due, derr := shared.ParseDate(cmd.String("due"))
	if derr != nil {
		return cli.Exit(derr.Error(), 1)
	}

	issue, err := forgejoSvc.UpdateIssue(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, forgejo_sdk.EditIssueOption{
		Deadline: &due,
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(issue)
}

func deadlineClearAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	remove := true
	_, err = forgejoSvc.UpdateIssue(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, forgejo_sdk.EditIssueOption{
		RemoveDeadline: &remove,
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Cleared due date for issue #%d", cmdCtx.Index))
}
