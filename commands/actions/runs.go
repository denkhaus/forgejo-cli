package actions

import (
	"context"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// runsCmd returns the `actions runs` subgroup.
func runsCmd() *cli.Command {
	return &cli.Command{
		Name:     "runs",
		Usage:    "Workflow run operations",
		Commands: []*cli.Command{runListCmd(), runViewCmd()},
	}
}

func runListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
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

	opts := forgejo_sdk.ListActionRunsOption{
		ListOptions: forgejo_sdk.ListOptions{Page: cmd.Int("page"), PageSize: cmd.Int("limit")},
	}
	if s := cmd.String("event"); s != "" {
		opts.Events = splitCSV(s)
	}
	if s := cmd.String("status"); s != "" {
		opts.Status = splitCSV(s)
	}
	if s := cmd.String("head-sha"); s != "" {
		opts.HeadSHA = s
	}
	if n := cmd.Int64("run-number"); n != 0 {
		opts.RunNumber = n
	}

	var runs []*models.ActionRun
	if cmd.Bool("all") {
		runs, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.ActionRun, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return forgejoSvc.ListActionRuns(cmdCtx.Owner, cmdCtx.Repo, opts)
		}, 50)
	} else {
		runs, err = forgejoSvc.ListActionRuns(cmdCtx.Owner, cmdCtx.Repo, opts)
	}
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintActionRuns(runs)
}

func runViewCmd() *cli.Command {
	return &cli.Command{
		Name:      "view",
		Usage:     "Show details of a workflow run",
		ArgsUsage: "<run-id>",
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

	run, err := forgejoSvc.GetActionRun(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintActionRunView(shared.MapActionRunToView(run))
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
