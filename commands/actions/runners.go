package actions

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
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
		Name:     "runners",
		Usage:    "Repository action runner operations",
		Commands: []*cli.Command{runnerListCmd(), runnerViewCmd(), runnerDeleteCmd(), runnerRegistrationTokenCmd()},
	}
}

func runnerListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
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

	opts := forgejo_sdk.ListActionRunnersOption{
		ListOptions: forgejo_sdk.ListOptions{Page: cmd.Int("page"), PageSize: cmd.Int("limit")},
	}

	var runners []*models.ActionRunner
	if cmd.Bool("all") {
		runners, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.ActionRunner, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return forgejoSvc.ListRepoRunners(cmdCtx.Owner, cmdCtx.Repo, opts)
		}, 50)
	} else {
		runners, err = forgejoSvc.ListRepoRunners(cmdCtx.Owner, cmdCtx.Repo, opts)
	}
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintActionRunners(runners)
}

func runnerViewCmd() *cli.Command {
	return &cli.Command{
		Name:      "view",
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

	runner, err := forgejoSvc.GetRepoRunner(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintActionRunnerView(shared.MapActionRunnerToView(runner))
}

func runnerDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      "delete",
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

	if err := forgejoSvc.DeleteRepoRunner(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted action runner %d", cmdCtx.Index))
}

func runnerRegistrationTokenCmd() *cli.Command {
	return &cli.Command{
		Name:   "registration-token",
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

	token, err := forgejoSvc.GetRepoRunnerRegistrationToken(cmdCtx.Owner, cmdCtx.Repo)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintRegistrationToken(token)
}
