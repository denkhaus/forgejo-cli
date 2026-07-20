package user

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

// userRunnersCmd returns the `user actions runners` subgroup (your runners).
// Runner output reuses the scope-agnostic PrintActionRunners/View/RegistrationToken.
func userRunnersCmd() *cli.Command {
	return &cli.Command{
		Name:     constants.Runners,
		Usage:    "Your action runner operations",
		Commands: []*cli.Command{userRunnerListCmd(), userRunnerViewCmd(), userRunnerDeleteCmd(), userRunnerRegistrationTokenCmd()},
	}
}

func userRunnerListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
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

	page := cmd.Int("page")
	limit := cmd.Int("limit")
	fetchAll := cmd.Bool("all")

	if err := doListUserRunners(outputSvc, forgejoSvc, page, limit, fetchAll); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListUserRunners lists user action runners. Extracted for testing.
func doListUserRunners(out output.OutputService, svc shared.ForgejoService, page, limit int, fetchAll bool) error {
	opts := forgejo_sdk.ListActionRunnersOption{
		ListOptions: forgejo_sdk.ListOptions{Page: page, PageSize: limit},
	}
	var runners []*models.ActionRunner
	var err error
	if fetchAll {
		runners, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.ActionRunner, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return svc.ListUserRunners(opts)
		}, 50)
	} else {
		runners, err = svc.ListUserRunners(opts)
	}
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintActionRunners(runners)
}

func userRunnerViewCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.View,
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

	if err := doViewUserRunner(outputSvc, forgejoSvc, runnerID); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doViewUserRunner views a user action runner. Extracted for testing.
func doViewUserRunner(out output.OutputService, svc shared.ForgejoService, runnerID int64) error {
	runner, err := svc.GetUserRunner(runnerID)
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintActionRunnerView(shared.MapActionRunnerToView(runner))
}

func userRunnerDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Delete,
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

	if err := doDeleteUserRunner(outputSvc, forgejoSvc, runnerID); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doDeleteUserRunner deletes a user action runner. Extracted for testing.
func doDeleteUserRunner(out output.OutputService, svc shared.ForgejoService, runnerID int64) error {
	if err := svc.DeleteUserRunner(runnerID); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Deleted user action runner %d", runnerID))
}

func userRunnerRegistrationTokenCmd() *cli.Command {
	return &cli.Command{
		Name:   constants.RegistrationToken,
		Usage:  "Get the token used to register an external runner for your account",
		Flags:  []cli.Flag{shared.OutputFlag},
		Action: userRunnerRegistrationTokenAction,
	}
}

func userRunnerRegistrationTokenAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	if err := doGetUserRunnerRegistrationToken(outputSvc, forgejoSvc); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doGetUserRunnerRegistrationToken gets the user runner registration token. Extracted for testing.
func doGetUserRunnerRegistrationToken(out output.OutputService, svc shared.ForgejoService) error {
	token, err := svc.GetMyRunnerRegistrationToken()
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintRegistrationToken(token)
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
