package user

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

// ActionsCmd returns the `user actions` subgroup (decision #45, Option A):
// the authenticated user's action secrets, variables, runners, and jobs.
func ActionsCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Actions,
		Usage: "Your Actions (variables, runners, jobs)",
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
// Forgejo 15.0.3 does not expose /user/actions/secrets (404) — it has
// user-scope variables/runners/jobs but not secrets (issue #67). The commands
// below are therefore Hidden and guarded: they don't appear in --help and, if
// invoked directly, exit with a clear "unsupported" message instead of a raw
// 404. Revert when Forgejo registers the route: drop Hidden:true +
// errUserActionSecretsUnsupported and restore the action bodies (tracker-driven, #67).
// The ForgejoService methods and do*-helpers below remain as the restore scaffold.

// errUserActionSecretsUnsupported is returned by the hidden user actions
// secret-* commands. Forgejo 15.0.3 lacks /user/actions/secrets (404); see #67.
func errUserActionSecretsUnsupported() error {
	return cli.Exit("Forgejo 15.0.3 does not expose /user/actions/secrets; user actions secret-* is hidden until supported (see issue #67)", 1)
}

func userSecretListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.SecretList,
		Aliases: []string{"secrets"},
		Usage:   "List your action secrets",
		Hidden:  true, // Forgejo 15.0.3 lacks /user/actions/secrets (#67)
		Flags:   []cli.Flag{shared.OutputFlag},
		Action:  userSecretListAction,
	}
}

func userSecretListAction(_ context.Context, _ *cli.Command) error {
	return errUserActionSecretsUnsupported()
}

// doListUserSecrets lists user action secrets. Extracted for testing.
func doListUserSecrets(out output.OutputService, svc shared.ForgejoService) error {
	secrets, err := svc.ListUserActionSecrets(forgejo_sdk.ListUserActionSecretOption{})
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(secrets)
}

func userSecretSetCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.SecretSet,
		Usage:     "Create one of your action secrets",
		Hidden:    true, // Forgejo 15.0.3 lacks /user/actions/secrets (#67)
		ArgsUsage: "<name>",
		Flags:     []cli.Flag{&cli.StringFlag{Name: "data", Usage: "Secret value"}},
		Action:    userSecretSetAction,
	}
}

func userSecretSetAction(_ context.Context, _ *cli.Command) error {
	return errUserActionSecretsUnsupported()
}

// doSetUserSecret sets a user action secret. Extracted for testing.
func doSetUserSecret(out output.OutputService, svc shared.ForgejoService, name, data string) error {
	if err := svc.CreateUserActionSecret(forgejo_sdk.CreateSecretOption{Name: name, Data: data}); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Set user action secret %s", name))
}

func userSecretDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.SecretDelete,
		Aliases:   []string{"secret-rm"},
		Usage:     "Delete one of your action secrets",
		Hidden:    true, // Forgejo 15.0.3 lacks /user/actions/secrets (#67)
		ArgsUsage: "<name>",
		Action:    userSecretDeleteAction,
	}
}

func userSecretDeleteAction(_ context.Context, _ *cli.Command) error {
	return errUserActionSecretsUnsupported()
}

// doDeleteUserSecret deletes a user action secret. Extracted for testing.
func doDeleteUserSecret(out output.OutputService, svc shared.ForgejoService, name string) error {
	if err := svc.DeleteUserActionSecret(name); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Deleted user action secret %s", name))
}

// --- variables ---

func userVariableListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.VariableList,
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

	if err := doListUserVariables(outputSvc, forgejoSvc); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListUserVariables lists user action variables. Extracted for testing.
func doListUserVariables(out output.OutputService, svc shared.ForgejoService) error {
	vars, err := svc.ListUserActionVariables(forgejo_sdk.ListUserActionVariablesOption{})
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(vars)
}

func userVariableGetCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.VariableGet,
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

	if err := doGetUserVariable(outputSvc, forgejoSvc, name); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doGetUserVariable gets a user action variable. Extracted for testing.
func doGetUserVariable(out output.OutputService, svc shared.ForgejoService, name string) error {
	v, err := svc.GetUserActionVariable(name)
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(v)
}

func userVariableSetCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.VariableSet,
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

	if err := doSetUserVariable(outputSvc, forgejoSvc, name, value); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doSetUserVariable sets a user action variable. Extracted for testing.
func doSetUserVariable(out output.OutputService, svc shared.ForgejoService, name, value string) error {
	if err := svc.CreateUserActionVariable(name, models.CreateVariableOption{Value: &value}); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Set user action variable %s", name))
}

func userVariableDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.VariableDelete,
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

	if err := doDeleteUserVariable(outputSvc, forgejoSvc, name); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doDeleteUserVariable deletes a user action variable. Extracted for testing.
func doDeleteUserVariable(out output.OutputService, svc shared.ForgejoService, name string) error {
	if err := svc.DeleteUserActionVariable(name); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Deleted user action variable %s", name))
}

// --- jobs ---

func userJobsCmd() *cli.Command {
	return &cli.Command{
		Name:     constants.Jobs,
		Usage:    "Your action runner jobs",
		Commands: []*cli.Command{userJobsSearchCmd()},
	}
}

func userJobsSearchCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Search,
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

	labels := cmd.String("labels")

	if err := doSearchUserRunnerJobs(outputSvc, forgejoSvc, labels); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doSearchUserRunnerJobs searches user runner jobs. Extracted for testing.
func doSearchUserRunnerJobs(out output.OutputService, svc shared.ForgejoService, labels string) error {
	opts := forgejo_sdk.SearchUserRunnerJobsOption{}
	if labels != "" {
		opts.Labels = splitCSV(labels)
	}
	jobs, err := svc.SearchUserRunnerJobs(opts)
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(jobs)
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
