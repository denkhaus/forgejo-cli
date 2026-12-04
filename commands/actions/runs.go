package actions

import (
	"context"
	"fmt"
	"strings"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	forgejo_sdk "github.com/denkhaus/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
	"github.com/urfave/cli/v3"
)

// runsCmd returns the `actions runs` subgroup.
func runsCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Runs,
		Usage: "Workflow run operations",
		Commands: []*cli.Command{
			runListCmd(),
			runViewCmd(),
			runJobsCmd(),
			runLogsCmd(),
			runCancelCmd(),
			runRerunCmd(),
			runDeleteCmd(),
			runArtifactsCmd(),
		},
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
			shared.ColorFlag,
			shared.FieldsFlag,
			shared.AllFlag,
			&cli.StringFlag{Name: "event", Usage: "Filter by event (comma-separated: push, pull_request, workflow_dispatch, …)"},
			&cli.StringFlag{Name: "status", Usage: "Filter by status (comma-separated: success, failure, running, …)"},
			&cli.StringFlag{Name: "head-sha", Usage: "Filter by head commit SHA"},
			&cli.Int64Flag{Name: "run-number", Usage: "Filter by run number"},
			shared.LimitFlag(5),
			shared.PageFlag(),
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
	output.ApplyOutput(cmd, outputSvc)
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
		}, shared.DefaultPaginationSize)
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
	output.ApplyOutput(cmd, outputSvc)

	if err := doViewActionRun(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doViewActionRun views a workflow run by run-number (the # shown by `runs list`).
// The run-number is resolved to the run's internal database id via ResolveRunID
// (GetActionRun's route needs the id, not the run-number). See #76, plan 0001.
func doViewActionRun(out output.OutputService, svc shared.ForgejoService, owner, repo string, runNumber int64) error {
	runID, err := shared.ResolveRunID(svc, owner, repo, runNumber)
	if err != nil {
		out.PrintError(err)
		return err
	}
	run, err := svc.GetActionRun(owner, repo, runID)
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintActionRunView(shared.MapActionRunToView(run))
}

func runCancelCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Cancel,
		Usage:     "Cancel a workflow run (by run-number, the # from `runs list`)",
		ArgsUsage: "<run-number>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    runCancelAction,
	}
}

func runCancelAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doCancelActionRun(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doCancelActionRun cancels a workflow run by run-number. Extracted for testing.
func doCancelActionRun(out output.OutputService, svc shared.ForgejoService, owner, repo string, runNumber int64) error {
	runID, err := shared.ResolveRunID(svc, owner, repo, runNumber)
	if err != nil {
		out.PrintError(err)
		return err
	}
	if err := svc.CancelActionRun(owner, repo, runID); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Cancelled workflow run %d", runNumber))
}

func runDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Delete,
		Aliases:   []string{"rm"},
		Usage:     "Delete a workflow run and its logs/artifacts (by run-number, the # from `runs list`)",
		ArgsUsage: "<run-number>",
		Flags:     []cli.Flag{shared.RepoFlag, shared.YesFlag},
		Action:    runDeleteAction,
	}
}

func runDeleteAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	// Deleting a run drops its logs/artifacts/history — confirm unless --yes.
	if !cmd.Bool("yes") {
		if err := shared.ConfirmDestructive(fmt.Sprintf("delete workflow run %d", cmdCtx.Index)); err != nil {
			return cli.Exit(err.Error(), 1)
		}
	}

	if err := doDeleteActionRun(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doDeleteActionRun deletes a workflow run by run-number. Extracted for testing.
func doDeleteActionRun(out output.OutputService, svc shared.ForgejoService, owner, repo string, runNumber int64) error {
	runID, err := shared.ResolveRunID(svc, owner, repo, runNumber)
	if err != nil {
		out.PrintError(err)
		return err
	}
	if err := svc.DeleteActionRun(owner, repo, runID); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Deleted workflow run %d", runNumber))
}

func runJobsCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Jobs,
		Usage:     "List the jobs of a workflow run (by run-number, the # from `runs list`)",
		ArgsUsage: "<run-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.ColorFlag,
			shared.FieldsFlag,
		},
		Action: runJobsAction,
	}
}

func runJobsAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)
	outputSvc.SetFields(output.ParseFields(cmd.String("fields")))

	if err := doListActionRunJobs(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListActionRunJobs lists the jobs of a workflow run by run-number. Extracted
// for testing. The job ID + attempt it surfaces are what `runs logs --job` (W3)
// consumes.
func doListActionRunJobs(out output.OutputService, svc shared.ForgejoService, owner, repo string, runNumber int64) error {
	runID, err := shared.ResolveRunID(svc, owner, repo, runNumber)
	if err != nil {
		out.PrintError(err)
		return err
	}
	jobs, err := svc.ListActionRunJobs(owner, repo, runID)
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintActionRunJobs(jobs)
}

func runRerunCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Rerun,
		Usage:     "Re-run a completed workflow run (by run-number; needs Forgejo 17+ on the server)",
		ArgsUsage: "<run-number>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    runRerunAction,
	}
}

func runRerunAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doRerunActionRun(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doRerunActionRun re-runs a workflow run by run-number. Extracted for testing.
// The server rejects rerunning a pending/running run with 400 ("may not be
// completed") — surfaced as a regular CLI error via PrintError.
func doRerunActionRun(out output.OutputService, svc shared.ForgejoService, owner, repo string, runNumber int64) error {
	runID, err := shared.ResolveRunID(svc, owner, repo, runNumber)
	if err != nil {
		out.PrintError(err)
		return err
	}
	if err := svc.RerunActionRun(owner, repo, runID); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Re-running workflow run %d", runNumber))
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
