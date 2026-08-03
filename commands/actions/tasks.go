package actions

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

// tasksCmd returns the `actions tasks` subgroup.
// Action tasks are runner-internal execution units (one per job-step on a
// runner); listing them is primarily a debugging/error-diagnosis aid (#55).
func tasksCmd() *cli.Command {
	return &cli.Command{
		Name:     constants.Tasks,
		Usage:    "Action task (runner execution unit) operations",
		Commands: []*cli.Command{taskListCmd()},
	}
}

func taskListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
		Aliases: []string{"ls"},
		Usage:   "List repository action tasks",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.ColorFlag,
			shared.FieldsFlag,
			shared.AllFlag,
			shared.LimitFlag(5),
			shared.PageFlag(),
		},
		Action: taskListAction,
	}
}

func taskListAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)
	outputSvc.SetFields(output.ParseFields(cmd.String("fields")))

	page := cmd.Int("page")
	limit := cmd.Int("limit")
	fetchAll := cmd.Bool("all")

	if err := doListActionTasks(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, page, limit, fetchAll); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListActionTasks lists repository action tasks. Extracted for testing.
func doListActionTasks(out output.OutputService, svc shared.ForgejoService, owner, repo string, page, limit int, fetchAll bool) error {
	opts := forgejo_sdk.ListActionTasksOption{
		ListOptions: forgejo_sdk.ListOptions{Page: page, PageSize: limit},
	}

	var tasks []*models.ActionTask
	var err error
	if fetchAll {
		tasks, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.ActionTask, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return svc.ListActionTasks(owner, repo, opts)
		}, shared.DefaultPaginationSize)
	} else {
		tasks, err = svc.ListActionTasks(owner, repo, opts)
	}
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintActionTasks(tasks)
}
