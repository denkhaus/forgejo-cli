package actions

import (
	"context"
	"fmt"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// runsCmd returns the `actions runs` subgroup.
func runsCmd() *cli.Command {
	return &cli.Command{
		Name:     constants.Runs,
		Usage:    "Workflow run operations",
		Commands: []*cli.Command{runListCmd(), runViewCmd()},
	}
}

func runListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
		Aliases: []string{"ls"},
		Usage:   "List workflow runs",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.FieldsFlag,
			shared.AllFlag,
			&cli.StringFlag{Name: "event", Usage: "Filter by event (comma-separated: push, pull_request, workflow_dispatch, …)"},
			&cli.StringFlag{Name: "status", Usage: "Filter by status (comma-separated: success, failure, running, …)"},
			&cli.StringFlag{Name: "head-sha", Usage: "Filter by head commit SHA"},
			&cli.Int64Flag{Name: "run-number", Usage: "Filter by run number"},
			&cli.IntFlag{Name: "limit", Usage: "Page size", Value: 5},
			&cli.IntFlag{Name: "page", Usage: "Page number (1-based)", Value: 1},
		},
		Action: runListAction,
	}
}

func runListAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))
	outputSvc.SetFields(output.ParseFields(cmd.String("fields")))

	page := cmd.Int("page")
	limit := cmd.Int("limit")
	fetchAll := cmd.Bool("all")
	eventFilter := cmd.String("event")
	statusFilter := cmd.String("status")
	headSHA := cmd.String("head-sha")
	runNumber := cmd.Int64("run-number")

	if err := doListActionRuns(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, page, limit, fetchAll, eventFilter, statusFilter, headSHA, runNumber); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListActionRuns lists workflow runs. Extracted for testing.
func doListActionRuns(out output.OutputService, svc shared.ForgejoService, owner, repo string, page, limit int, fetchAll bool, eventFilter, statusFilter, headSHA string, runNumber int64) error {
	opts := forgejo_sdk.ListActionRunsOption{
		ListOptions: forgejo_sdk.ListOptions{Page: page, PageSize: limit},
	}
	if eventFilter != "" {
		opts.Events = splitCSV(eventFilter)
	}
	if statusFilter != "" {
		opts.Status = splitCSV(statusFilter)
	}
	if headSHA != "" {
		opts.HeadSHA = headSHA
	}
	if runNumber != 0 {
		opts.RunNumber = runNumber
	}

	var runs []*models.ActionRun
	var err error
	if fetchAll {
		runs, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.ActionRun, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return svc.ListActionRuns(owner, repo, opts)
		}, 50)
	} else {
		runs, err = svc.ListActionRuns(owner, repo, opts)
	}
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintActionRuns(runs)
}

func runViewCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.View,
		Usage:     "Show details of a workflow run (by run-number, the # from `runs list`)",
		ArgsUsage: "<run-number>",
		Flags:     []cli.Flag{shared.RepoFlag, shared.OutputFlag},
		Action:    runViewAction,
	}
}

func runViewAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	if err := doViewActionRun(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doViewActionRun views a workflow run by run-number (the # shown by `runs list`).
// The run-number (ActionRun.Index, repo-unique) is resolved to the run's database
// id via ListActionRuns, then fetched in full by id — GetActionRun's API route
// needs the id, not the run-number. See #76.
func doViewActionRun(out output.OutputService, svc shared.ForgejoService, owner, repo string, runNumber int64) error {
	runs, err := svc.ListActionRuns(owner, repo, forgejo_sdk.ListActionRunsOption{
		ListOptions: forgejo_sdk.ListOptions{Page: 1, PageSize: 5},
		RunNumber:   runNumber,
	})
	if err != nil {
		out.PrintError(err)
		return err
	}
	if len(runs) == 0 {
		err := fmt.Errorf("no workflow run with run-number %d", runNumber)
		out.PrintError(err)
		return err
	}
	run, err := svc.GetActionRun(owner, repo, runs[0].ID)
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintActionRunView(shared.MapActionRunToView(run))
}

// splitCSV splits a comma-separated string into trimmed, non-empty values.
func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
