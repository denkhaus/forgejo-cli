package user

import (
	"context"
	"fmt"
	"strconv"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// userRunnersCmd returns the `user actions runners` subgroup (your runners).
// Runner output reuses the scope-agnostic PrintActionRunners/View/RegistrationToken.
func userRunnersCmd() *cli.Command {
	return &cli.Command{
		Name:     "runners",
		Usage:    "Your action runner operations",
		Commands: []*cli.Command{userRunnerListCmd(), userRunnerViewCmd(), userRunnerDeleteCmd(), userRunnerRegistrationTokenCmd()},
	}
}

func userRunnerListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Aliases: []string{"ls"},
		Usage:   "List your action runners",
		Flags: []cli.Flag{
			shared.OutputFlag,
			shared.FieldsFlag,
			shared.AllFlag,
			&cli.IntFlag{Name: "limit", Usage: "Page size", Value: 5},
			&cli.IntFlag{Name: "page", Usage: "Page number (1-based)", Value: 1},
		},
		Action: userRunnerListAction,
	}
}

func userRunnerListAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))
	outputSvc.SetFields(output.ParseFields(cmd.String("fields")))

	opts := forgejo_sdk.ListActionRunnersOption{
		ListOptions: forgejo_sdk.ListOptions{Page: cmd.Int("page"), PageSize: cmd.Int("limit")},
	}
	var runners []*models.ActionRunner
	var err error
	if cmd.Bool("all") {
		runners, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.ActionRunner, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return forgejoSvc.ListUserRunners(opts)
		}, 50)
	} else {
		runners, err = forgejoSvc.ListUserRunners(opts)
	}
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintActionRunners(runners)
}

func userRunnerViewCmd() *cli.Command {
	return &cli.Command{
		Name:      "view",
		Usage:     "Show details of one of your action runners",
		ArgsUsage: "<runner-id>",
		Flags:     []cli.Flag{shared.OutputFlag},
		Action:    userRunnerViewAction,
	}
}

func userRunnerViewAction(ctx context.Context, cmd *cli.Command) error {
	runnerID, err := requireRunnerID(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	runner, err := forgejoSvc.GetUserRunner(runnerID)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintActionRunnerView(shared.MapActionRunnerToView(runner))
}

func userRunnerDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      "delete",
		Aliases:   []string{"rm"},
		Usage:     "Delete one of your action runners",
		ArgsUsage: "<runner-id>",
		Action:    userRunnerDeleteAction,
	}
}

func userRunnerDeleteAction(ctx context.Context, cmd *cli.Command) error {
	runnerID, err := requireRunnerID(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := forgejoSvc.DeleteUserRunner(runnerID); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted user action runner %s", strconv.FormatInt(runnerID, 10)))
}

func userRunnerRegistrationTokenCmd() *cli.Command {
	return &cli.Command{
		Name:   "registration-token",
		Usage:  "Get the token used to register an external runner for your account",
		Flags:  []cli.Flag{shared.OutputFlag},
		Action: userRunnerRegistrationTokenAction,
	}
}

func userRunnerRegistrationTokenAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	token, err := forgejoSvc.GetMyRunnerRegistrationToken()
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintRegistrationToken(token)
}

// requireRunnerID parses the positional <runner-id> arg.
func requireRunnerID(cmd *cli.Command) (int64, error) {
	if cmd.NArg() == 0 {
		return 0, cli.Exit("usage: "+cmd.FullName()+" <runner-id>", 1)
	}
	id, err := shared.ParseIndex(cmd.Args().First())
	if err != nil {
		return 0, cli.Exit("invalid runner id: "+cmd.Args().First(), 1)
	}
	return id, nil
}
