package user

import (
	"context"
	"fmt"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ActionsCmd returns the `user actions` subgroup (decision #45, Option A):
// the authenticated user's action secrets, variables, runners, and jobs.
func ActionsCmd() *cli.Command {
	return &cli.Command{
		Name:  "actions",
		Usage: "Your Actions (secrets, variables, runners, jobs)",
		Commands: []*cli.Command{
			userSecretListCmd(),
			userSecretSetCmd(),
			userSecretDeleteCmd(),
			userVariableListCmd(),
			userVariableGetCmd(),
			userVariableSetCmd(),
			userVariableDeleteCmd(),
			userRunnersCmd(),
			userJobsCmd(),
		},
	}
}

// requireName returns the positional <name> arg or exits.
func requireName(cmd *cli.Command) (string, error) {
	if cmd.NArg() == 0 {
		return "", cli.Exit("name is required", 1)
	}
	return cmd.Args().First(), nil
}

// --- secrets ---
// NOTE: Forgejo 15.0.3 does not expose /user/actions/secrets (404) — it has
// user-scope variables/runners/jobs but not secrets. These commands target
// Forgejo versions that support user-scoped action secrets.

func userSecretListCmd() *cli.Command {
	return &cli.Command{
		Name:    "secret-list",
		Aliases: []string{"secrets"},
		Usage:   "List your action secrets",
		Flags:   []cli.Flag{shared.OutputFlag},
		Action:  userSecretListAction,
	}
}

func userSecretListAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	secrets, err := forgejoSvc.ListUserActionSecrets(forgejo_sdk.ListUserActionSecretOption{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.Print(secrets)
}

func userSecretSetCmd() *cli.Command {
	return &cli.Command{
		Name:      "secret-set",
		Usage:     "Create one of your action secrets",
		ArgsUsage: "<name>",
		Flags:     []cli.Flag{&cli.StringFlag{Name: "data", Usage: "Secret value", Required: true}},
		Action:    userSecretSetAction,
	}
}

func userSecretSetAction(ctx context.Context, cmd *cli.Command) error {
	name, err := requireName(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := forgejoSvc.CreateUserActionSecret(forgejo_sdk.CreateSecretOption{Name: name, Data: cmd.String("data")}); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Set user action secret %s", name))
}

func userSecretDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      "secret-delete",
		Aliases:   []string{"secret-rm"},
		Usage:     "Delete one of your action secrets",
		ArgsUsage: "<name>",
		Action:    userSecretDeleteAction,
	}
}

func userSecretDeleteAction(ctx context.Context, cmd *cli.Command) error {
	name, err := requireName(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := forgejoSvc.DeleteUserActionSecret(name); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted user action secret %s", name))
}

// --- variables ---

func userVariableListCmd() *cli.Command {
	return &cli.Command{
		Name:    "variable-list",
		Aliases: []string{"variables"},
		Usage:   "List your action variables",
		Flags:   []cli.Flag{shared.OutputFlag},
		Action:  userVariableListAction,
	}
}

func userVariableListAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	vars, err := forgejoSvc.ListUserActionVariables(forgejo_sdk.ListUserActionVariablesOption{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.Print(vars)
}

func userVariableGetCmd() *cli.Command {
	return &cli.Command{
		Name:      "variable-get",
		Usage:     "Show one of your action variables",
		ArgsUsage: "<name>",
		Flags:     []cli.Flag{shared.OutputFlag},
		Action:    userVariableGetAction,
	}
}

func userVariableGetAction(ctx context.Context, cmd *cli.Command) error {
	name, err := requireName(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	v, err := forgejoSvc.GetUserActionVariable(name)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.Print(v)
}

func userVariableSetCmd() *cli.Command {
	return &cli.Command{
		Name:      "variable-set",
		Usage:     "Create one of your action variables",
		ArgsUsage: "<name>",
		Flags:     []cli.Flag{&cli.StringFlag{Name: "data", Usage: "Variable value", Required: true}},
		Action:    userVariableSetAction,
	}
}

func userVariableSetAction(ctx context.Context, cmd *cli.Command) error {
	name, err := requireName(cmd)
	if err != nil {
		return err
	}
	value := cmd.String("data")
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := forgejoSvc.CreateUserActionVariable(name, models.CreateVariableOption{Value: &value}); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Set user action variable %s", name))
}

func userVariableDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      "variable-delete",
		Aliases:   []string{"variable-rm"},
		Usage:     "Delete one of your action variables",
		ArgsUsage: "<name>",
		Action:    userVariableDeleteAction,
	}
}

func userVariableDeleteAction(ctx context.Context, cmd *cli.Command) error {
	name, err := requireName(cmd)
	if err != nil {
		return err
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := forgejoSvc.DeleteUserActionVariable(name); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted user action variable %s", name))
}

// --- jobs ---

func userJobsCmd() *cli.Command {
	return &cli.Command{
		Name:     "jobs",
		Usage:    "Your action runner jobs",
		Commands: []*cli.Command{userJobsSearchCmd()},
	}
}

func userJobsSearchCmd() *cli.Command {
	return &cli.Command{
		Name:  "search",
		Usage: "Search your action runner jobs",
		Flags: []cli.Flag{
			shared.OutputFlag,
			&cli.StringFlag{Name: "labels", Usage: "Filter by runner labels (comma-separated)"},
		},
		Action: userJobsSearchAction,
	}
}

func userJobsSearchAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	opts := forgejo_sdk.SearchUserRunnerJobsOption{}
	if l := cmd.String("labels"); l != "" {
		opts.Labels = splitCSV(l)
	}
	jobs, err := forgejoSvc.SearchUserRunnerJobs(opts)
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
