package issue

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// DeadlineCmd returns the issue deadline command group.
func DeadlineCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Deadline,
		Usage: "Set or clear an issue's due date",
		Commands: []*cli.Command{
			deadlineSetCmd(),
			deadlineClearCmd(),
		},
	}
}

func deadlineSetCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Set,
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
		Name:      constants.Clear,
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

	dueDate := cmd.String("due")
	return doSetDeadline(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, dueDate)
}

// doSetDeadline sets the due date for an issue.
func doSetDeadline(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, dueDate string) error {
	due, derr := shared.ParseDate(dueDate)
	if derr != nil {
		return derr
	}

	issue, err := forgejoSvc.UpdateIssue(owner, repo, index, forgejo_sdk.EditIssueOption{
		Deadline: &due,
	})
	if err != nil {
		outputSvc.PrintError(err)
		return err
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

	return doClearDeadline(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index)
}

// doClearDeadline removes the due date from an issue.
func doClearDeadline(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64) error {
	remove := true
	_, err := forgejoSvc.UpdateIssue(owner, repo, index, forgejo_sdk.EditIssueOption{
		RemoveDeadline: &remove,
	})
	if err != nil {
		outputSvc.PrintError(err)
		return err
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Cleared due date for issue #%d", index))
}
