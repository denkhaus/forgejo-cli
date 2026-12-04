// Package actions provides Actions/CI CLI commands for forgejo-cli.
package actions

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	forgejo_sdk "github.com/denkhaus/forgejo-sdk/forgejo/v2"
	"github.com/urfave/cli/v3"
)

// Command returns the actions command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:  constants.Actions,
		Usage: "Manage repository Actions (secrets, runs, runners, tasks)",
		Commands: []*cli.Command{
			secretListCmd(),
			secretSetCmd(),
			secretUpdateCmd(),
			secretDeleteCmd(),
			variableListCmd(),
			variableGetCmd(),
			variableSetCmd(),
			variableUpdateCmd(),
			variableDeleteCmd(),
			runsCmd(),
			JobCmd(),
			artifactsCmd(),
			tasksCmd(),
			runnersCmd(),
			dispatchCmd(),
		},
	}
}

func secretListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.SecretList,
		Aliases: []string{"secrets"},
		Usage:   "List repository action secrets",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.FieldsFlag,
			shared.ColorFlag,
		},
		Action: secretListAction,
	}
}

func secretSetCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.SecretSet,
		Usage:     "Create or update a repository action secret",
		ArgsUsage: "<name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.DataFlag,
		},
		Action: secretSetAction,
	}
}

func secretDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.SecretDelete,
		Aliases:   []string{"secret-rm"},
		Usage:     "Delete a repository action secret",
		ArgsUsage: "<name>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    secretDeleteAction,
	}
}

func secretUpdateCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.SecretUpdate,
		Usage:     "Update a repository action secret (fails if it does not exist)",
		ArgsUsage: "<name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.DataFlag,
		},
		Action: secretUpdateAction,
	}
}

func secretListAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)

	if err := doListActionSecrets(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListActionSecrets lists action secrets. Extracted for testing.
func doListActionSecrets(out output.OutputService, svc shared.ForgejoService, owner, repo string) error {
	secrets, err := svc.ListRepoActionSecrets(owner, repo, forgejo_sdk.ListRepoActionSecretOption{})
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(secrets)
}

func secretSetAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("secret name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doSetActionSecret(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First(), cmd.String("data")); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doSetActionSecret sets an action secret. Extracted for testing.
func doSetActionSecret(out output.OutputService, svc shared.ForgejoService, owner, repo, name, data string) error {
	if err := svc.CreateRepoActionSecret(owner, repo, forgejo_sdk.CreateSecretOption{
		Name: name,
		Data: data,
	}); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Set action secret %s", name))
}

func secretDeleteAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("secret name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doDeleteActionSecret(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First()); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doDeleteActionSecret deletes an action secret. Extracted for testing.
func doDeleteActionSecret(out output.OutputService, svc shared.ForgejoService, owner, repo, name string) error {
	if err := svc.DeleteRepoActionSecret(owner, repo, name); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Deleted action secret %s", name))
}

func secretUpdateAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("secret name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doUpdateActionSecret(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First(), cmd.String("data")); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doUpdateActionSecret updates an action secret. Extracted for testing.
func doUpdateActionSecret(out output.OutputService, svc shared.ForgejoService, owner, repo, name, data string) error {
	if err := svc.UpdateRepoActionSecret(owner, repo, name, forgejo_sdk.UpdateRepoActionSecretOption{
		Name:  name,
		Value: data,
	}); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Updated action secret %s", name))
}
