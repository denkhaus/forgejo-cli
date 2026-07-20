package actions

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// runnersCmd returns the `actions runners` subgroup.
// Surface per decision #46: list / view / delete / registration-token (token-only;
// no interactive register this wave).
func runnersCmd() *cli.Command {
	return &cli.Command{
		Name:     constants.Runners,
		Usage:    "Repository action runner operations",
		Commands: []*cli.Command{runnerListCmd(), runnerViewCmd(), runnerDeleteCmd(), runnerRegistrationTokenCmd()},
	}
}

func runnerListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
		Aliases: []string{"ls"},
		Usage:   "List repository action runners",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.FieldsFlag,
			shared.AllFlag,
			&cli.IntFlag{Name: "limit", Usage: "Page size", Value: 5},
			&cli.IntFlag{Name: "page", Usage: "Page number (1-based)", Value: 1},
		},
		Action: runnerListAction,
	}
}

func runnerListAction(ctx context.Context, cmd *cli.Command) error {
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

	if err := doListRepoRunners(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, page, limit, fetchAll); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListRepoRunners lists repository action runners. Extracted for testing.
func doListRepoRunners(out output.OutputService, svc shared.ForgejoService, owner, repo string, page, limit int, fetchAll bool) error {
	opts := forgejo_sdk.ListActionRunnersOption{
		ListOptions: forgejo_sdk.ListOptions{Page: page, PageSize: limit},
	}

	var runners []*models.ActionRunner
	var err error
	if fetchAll {
		runners, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.ActionRunner, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return svc.ListRepoRunners(owner, repo, opts)
		}, 50)
	} else {
		runners, err = svc.ListRepoRunners(owner, repo, opts)
	}
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintActionRunners(runners)
}

func runnerViewCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.View,
		Usage:     "Show details of a repository action runner",
		ArgsUsage: "<runner-id>",
		Flags:     []cli.Flag{shared.RepoFlag, shared.OutputFlag},
		Action:    runnerViewAction,
	}
}

func runnerViewAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	if err := doViewRepoRunner(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doViewRepoRunner views a repository action runner. Extracted for testing.
func doViewRepoRunner(out output.OutputService, svc shared.ForgejoService, owner, repo string, index int64) error {
	runner, err := svc.GetRepoRunner(owner, repo, index)
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintActionRunnerView(shared.MapActionRunnerToView(runner))
}

func runnerDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Delete,
		Aliases:   []string{"rm"},
		Usage:     "Delete a repository action runner",
		ArgsUsage: "<runner-id>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    runnerDeleteAction,
	}
}

func runnerDeleteAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doDeleteRepoRunner(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doDeleteRepoRunner deletes a repository action runner. Extracted for testing.
func doDeleteRepoRunner(out output.OutputService, svc shared.ForgejoService, owner, repo string, index int64) error {
	if err := svc.DeleteRepoRunner(owner, repo, index); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Deleted action runner %d", index))
}

func runnerRegistrationTokenCmd() *cli.Command {
	return &cli.Command{
		Name:   constants.RegistrationToken,
		Usage:  "Get the token used to register an external runner for this repository",
		Flags:  []cli.Flag{shared.RepoFlag, shared.OutputFlag},
		Action: runnerRegistrationTokenAction,
	}
}

func runnerRegistrationTokenAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	if err := doGetRepoRunnerRegistrationToken(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doGetRepoRunnerRegistrationToken gets the registration token. Extracted for testing.
func doGetRepoRunnerRegistrationToken(out output.OutputService, svc shared.ForgejoService, owner, repo string) error {
	token, err := svc.GetRepoRunnerRegistrationToken(owner, repo)
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintRegistrationToken(token)
}
