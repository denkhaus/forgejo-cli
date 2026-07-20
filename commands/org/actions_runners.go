package org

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

// orgRunnersCmd returns the `org actions runners` subgroup.
// Runner output reuses the scope-agnostic PrintActionRunners/PrintActionRunnerView/
// PrintRegistrationToken from decision #46/#54.
func orgRunnersCmd() *cli.Command {
	return &cli.Command{
		Name:     constants.Runners,
		Usage:    "Organization action runner operations",
		Commands: []*cli.Command{orgRunnerListCmd(), orgRunnerViewCmd(), orgRunnerDeleteCmd(), orgRunnerRegistrationTokenCmd()},
	}
}

func orgRunnerListCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.List,
		Aliases:   []string{"ls"},
		Usage:     "List organization action runners",
		ArgsUsage: "<org>",
		Flags: []cli.Flag{
			shared.OutputFlag,
			shared.FieldsFlag,
			shared.AllFlag,
			&cli.IntFlag{Name: "limit", Usage: "Page size", Value: 5},
			&cli.IntFlag{Name: "page", Usage: "Page number (1-based)", Value: 1},
		},
		Action: orgRunnerListAction,
	}
}

func orgRunnerListAction(ctx context.Context, cmd *cli.Command) error {
	org, err := requireOrg(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))
	outputSvc.SetFields(output.ParseFields(cmd.String("fields")))

	all := cmd.Bool("all")
	page := cmd.Int("page")
	limit := cmd.Int("limit")
	return performListOrgRunners(outputSvc, forgejoSvc, org, all, page, limit)
}

// performListOrgRunners lists organization action runners.
func performListOrgRunners(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org string, all bool, page, limit int) error {
	opts := forgejo_sdk.ListActionRunnersOption{
		ListOptions: forgejo_sdk.ListOptions{Page: page, PageSize: limit},
	}
	var runners []*models.ActionRunner
	var err error
	if all {
		runners, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.ActionRunner, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return forgejoSvc.ListOrgRunners(org, opts)
		}, 50)
	} else {
		runners, err = forgejoSvc.ListOrgRunners(org, opts)
	}
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintActionRunners(runners)
}

func orgRunnerViewCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.View,
		Usage:     "Show details of an organization action runner",
		ArgsUsage: "<org> <runner-id>",
		Flags:     []cli.Flag{shared.OutputFlag},
		Action:    orgRunnerViewAction,
	}
}

func orgRunnerViewAction(ctx context.Context, cmd *cli.Command) error {
	org, runnerID, err := requireOrgAndID(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	return performViewOrgRunner(outputSvc, forgejoSvc, org, runnerID)
}

// performViewOrgRunner views an organization action runner.
func performViewOrgRunner(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org string, runnerID int64) error {
	runner, err := forgejoSvc.GetOrgRunner(org, runnerID)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintActionRunnerView(shared.MapActionRunnerToView(runner))
}

func orgRunnerDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Delete,
		Aliases:   []string{"rm"},
		Usage:     "Delete an organization action runner",
		ArgsUsage: "<org> <runner-id>",
		Action:    orgRunnerDeleteAction,
	}
}

func orgRunnerDeleteAction(ctx context.Context, cmd *cli.Command) error {
	org, runnerID, err := requireOrgAndID(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performDeleteOrgRunner(outputSvc, forgejoSvc, org, runnerID)
}

// performDeleteOrgRunner deletes an organization action runner.
func performDeleteOrgRunner(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org string, runnerID int64) error {
	if err := forgejoSvc.DeleteOrgRunner(org, runnerID); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted org action runner %s/%d", org, runnerID))
}

func orgRunnerRegistrationTokenCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.RegistrationToken,
		Usage:     "Get the token used to register an external runner for this organization",
		ArgsUsage: "<org>",
		Flags:     []cli.Flag{shared.OutputFlag},
		Action:    orgRunnerRegistrationTokenAction,
	}
}

func orgRunnerRegistrationTokenAction(ctx context.Context, cmd *cli.Command) error {
	org, err := requireOrg(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	return performGetOrgRunnerRegistrationToken(outputSvc, forgejoSvc, org)
}

// performGetOrgRunnerRegistrationToken gets the registration token for an organization action runner.
func performGetOrgRunnerRegistrationToken(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org string) error {
	token, err := forgejoSvc.GetOrgRunnerRegistrationToken(org)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintRegistrationToken(token)
}

// requireOrgAndID parses the positional <org> <id> args.
func requireOrgAndID(cmd *cli.Command) (string, int64, error) {
	if cmd.NArg() < 2 {
		return "", 0, cli.Exit("usage: "+cmd.FullName()+" <org> <runner-id>", 1)
	}
	id, err := shared.ParseIndex(cmd.Args().Get(1))
	if err != nil {
		return "", 0, cli.Exit("invalid runner id: "+cmd.Args().Get(1), 1)
	}
	return cmd.Args().Get(0), id, nil
}
