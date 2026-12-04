package actions

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// JobCmd returns the `actions job` subgroup. Job ids are the internal ids
// surfaced by `actions runs jobs` / `actions job view` — the job-scoped routes
// have no run-number-style aliasing.
func JobCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Job,
		Usage: "Workflow job operations (needs Forgejo 17+ on the server)",
		Commands: []*cli.Command{
			jobViewCmd(),
			jobRerunCmd(),
		},
	}
}

func jobViewCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.View,
		Usage:     "Show a workflow job's details and steps (by job id, from `runs jobs`; needs Forgejo 17+)",
		ArgsUsage: "<job-id>",
		Flags:     []cli.Flag{shared.RepoFlag, shared.OutputFlag},
		Action:    jobViewAction,
	}
}

func jobViewAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)

	if err := doViewActionRunJob(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doViewActionRunJob fetches a workflow job incl. its step list. Extracted for
// testing.
func doViewActionRunJob(out output.OutputService, svc shared.ForgejoService, owner, repo string, jobID int64) error {
	job, err := svc.GetActionRunJob(owner, repo, jobID)
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintActionRunJobView(shared.MapActionRunJobToView(job))
}

func jobRerunCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Rerun,
		Usage:     "Re-run a completed workflow job and its dependents (by job id; needs Forgejo 17+)",
		ArgsUsage: "<job-id>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    jobRerunAction,
	}
}

func jobRerunAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doRerunActionJob(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doRerunActionJob re-runs a workflow job by internal id. Extracted for
// testing. The server rejects rerunning a pending/running job with 400
// ("may not be completed") — surfaced as a regular CLI error via PrintError.
func doRerunActionJob(out output.OutputService, svc shared.ForgejoService, owner, repo string, jobID int64) error {
	if err := svc.RerunActionJob(owner, repo, jobID); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Re-running workflow job %d", jobID))
}
