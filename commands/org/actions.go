package org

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

// ActionsCmd returns the `org actions` subgroup (decision #45, Option A):
// organization-scoped secrets, variables, runners, and jobs.
func ActionsCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Actions,
		Usage: "Organization Actions (secrets, variables, runners, jobs)",
		Commands: []*cli.Command{
			orgSecretListCmd(),
			orgSecretSetCmd(),
			orgSecretDeleteCmd(),
			orgVariableListCmd(),
			orgVariableGetCmd(),
			orgVariableSetCmd(),
			orgVariableDeleteCmd(),
			orgRunnersCmd(),
			orgJobsCmd(),
		},
	}
}

// requireOrg returns the positional <org> arg or exits.
func requireOrg(cmd *cli.Command) (string, error) {
	if cmd.NArg() == 0 {
		return "", cli.Exit("organization name is required", 1)
	}
	return cmd.Args().First(), nil
}

// requireOrgAndName returns the positional <org> <name> args or exits.
func requireOrgAndName(cmd *cli.Command) (string, string, error) {
	if cmd.NArg() < 2 {
		return "", "", cli.Exit("usage: "+cmd.FullName()+" <org> <name>", 1)
	}
	return cmd.Args().Get(0), cmd.Args().Get(1), nil
}

// --- secrets ---

func orgSecretListCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.SecretList,
		Aliases:   []string{"secrets"},
		Usage:     "List organization action secrets",
		ArgsUsage: "<org>",
		Flags:     []cli.Flag{shared.OutputFlag},
		Action:    orgSecretListAction,
	}
}

func orgSecretListAction(ctx context.Context, cmd *cli.Command) error {
	org, err := requireOrg(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	return performListOrgSecrets(outputSvc, forgejoSvc, org)
}

// performListOrgSecrets lists organization action secrets.
func performListOrgSecrets(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org string) error {
	secrets, err := forgejoSvc.ListOrgActionSecrets(org, forgejo_sdk.ListOrgActionSecretOption{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.Print(secrets)
}

func orgSecretSetCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.SecretSet,
		Usage:     "Create an organization action secret",
		ArgsUsage: "<org> <name>",
		Flags:     []cli.Flag{&cli.StringFlag{Name: "data", Usage: "Secret value", Required: true}},
		Action:    orgSecretSetAction,
	}
}

func orgSecretSetAction(ctx context.Context, cmd *cli.Command) error {
	org, name, err := requireOrgAndName(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performSetOrgSecret(outputSvc, forgejoSvc, org, name, cmd.String("data"))
}

// performSetOrgSecret sets an organization action secret.
func performSetOrgSecret(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org, name, data string) error {
	if err := forgejoSvc.CreateOrgActionSecret(org, forgejo_sdk.CreateSecretOption{Name: name, Data: data}); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Set org action secret %s/%s", org, name))
}

func orgSecretDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.SecretDelete,
		Aliases:   []string{"secret-rm"},
		Usage:     "Delete an organization action secret",
		ArgsUsage: "<org> <name>",
		Action:    orgSecretDeleteAction,
	}
}

func orgSecretDeleteAction(ctx context.Context, cmd *cli.Command) error {
	org, name, err := requireOrgAndName(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performDeleteOrgSecret(outputSvc, forgejoSvc, org, name)
}

// performDeleteOrgSecret deletes an organization action secret.
func performDeleteOrgSecret(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org, name string) error {
	if err := forgejoSvc.DeleteOrgActionSecret(org, name); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted org action secret %s/%s", org, name))
}

// --- variables ---

func orgVariableListCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.VariableList,
		Aliases:   []string{"variables"},
		Usage:     "List organization action variables",
		ArgsUsage: "<org>",
		Flags:     []cli.Flag{shared.OutputFlag},
		Action:    orgVariableListAction,
	}
}

func orgVariableListAction(ctx context.Context, cmd *cli.Command) error {
	org, err := requireOrg(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	return performListOrgVariables(outputSvc, forgejoSvc, org)
}

// performListOrgVariables lists organization action variables.
func performListOrgVariables(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org string) error {
	vars, err := forgejoSvc.ListOrgActionVariables(org, forgejo_sdk.ListOrgActionVariablesOption{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.Print(vars)
}

func orgVariableGetCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.VariableGet,
		Usage:     "Show an organization action variable",
		ArgsUsage: "<org> <name>",
		Flags:     []cli.Flag{shared.OutputFlag},
		Action:    orgVariableGetAction,
	}
}

func orgVariableGetAction(ctx context.Context, cmd *cli.Command) error {
	org, name, err := requireOrgAndName(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	return performGetOrgVariable(outputSvc, forgejoSvc, org, name)
}

// performGetOrgVariable gets an organization action variable.
func performGetOrgVariable(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org, name string) error {
	v, err := forgejoSvc.GetOrgActionVariable(org, name)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.Print(v)
}

func orgVariableSetCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.VariableSet,
		Usage:     "Create an organization action variable",
		ArgsUsage: "<org> <name>",
		Flags:     []cli.Flag{&cli.StringFlag{Name: "data", Usage: "Variable value", Required: true}},
		Action:    orgVariableSetAction,
	}
}

func orgVariableSetAction(ctx context.Context, cmd *cli.Command) error {
	org, name, err := requireOrgAndName(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performSetOrgVariable(outputSvc, forgejoSvc, org, name, cmd.String("data"))
}

// performSetOrgVariable sets an organization action variable.
func performSetOrgVariable(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org, name, value string) error {
	if err := forgejoSvc.CreateOrgActionVariable(org, name, models.CreateVariableOption{Value: &value}); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Set org action variable %s/%s", org, name))
}

func orgVariableDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.VariableDelete,
		Aliases:   []string{"variable-rm"},
		Usage:     "Delete an organization action variable",
		ArgsUsage: "<org> <name>",
		Action:    orgVariableDeleteAction,
	}
}

func orgVariableDeleteAction(ctx context.Context, cmd *cli.Command) error {
	org, name, err := requireOrgAndName(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performDeleteOrgVariable(outputSvc, forgejoSvc, org, name)
}

// performDeleteOrgVariable deletes an organization action variable.
func performDeleteOrgVariable(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org, name string) error {
	if err := forgejoSvc.DeleteOrgActionVariable(org, name); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted org action variable %s/%s", org, name))
}

// --- jobs ---

func orgJobsCmd() *cli.Command {
	return &cli.Command{
		Name:     constants.Jobs,
		Usage:    "Organization action runner jobs",
		Commands: []*cli.Command{orgJobsSearchCmd()},
	}
}

func orgJobsSearchCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Search,
		Usage:     "Search organization action runner jobs",
		ArgsUsage: "<org>",
		Flags: []cli.Flag{
			shared.OutputFlag,
			&cli.StringFlag{Name: "labels", Usage: "Filter by runner labels (comma-separated)"},
		},
		Action: orgJobsSearchAction,
	}
}

func orgJobsSearchAction(ctx context.Context, cmd *cli.Command) error {
	org, err := requireOrg(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	labels := []string{}
	if l := cmd.String("labels"); l != "" {
		labels = splitCSV(l)
	}
	return performSearchOrgRunnerJobs(outputSvc, forgejoSvc, org, labels)
}

// performSearchOrgRunnerJobs searches organization action runner jobs.
func performSearchOrgRunnerJobs(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org string, labels []string) error {
	opts := forgejo_sdk.SearchOrgRunnerJobsOption{Labels: labels}
	jobs, err := forgejoSvc.SearchOrgRunnerJobs(org, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.Print(jobs)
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
