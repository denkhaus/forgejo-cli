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

// --- repository action variables (CRUD) ---

func variableListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.VariableList,
		Aliases: []string{"variables"},
		Usage:   "List repository action variables",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.FieldsFlag,
			shared.ColorFlag,
		},
		Action: variableListAction,
	}
}

func variableGetCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.VariableGet,
		Usage:     "Show a repository action variable",
		ArgsUsage: "<name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
		},
		Action: variableGetAction,
	}
}

func variableSetCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.VariableSet,
		Usage:     "Create a repository action variable",
		ArgsUsage: "<name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.DataFlag,
		},
		Action: variableSetAction,
	}
}

func variableUpdateCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.VariableUpdate,
		Usage:     "Update a repository action variable",
		ArgsUsage: "<name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.DataFlag,
		},
		Action: variableUpdateAction,
	}
}

func variableDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.VariableDelete,
		Aliases:   []string{"variable-rm"},
		Usage:     "Delete a repository action variable",
		ArgsUsage: "<name>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    variableDeleteAction,
	}
}

func variableListAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)

	if err := doListActionVariables(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListActionVariables lists action variables. Extracted for testing.
func doListActionVariables(out output.OutputService, svc shared.ForgejoService, owner, repo string) error {
	variables, err := svc.ListRepoActionVariables(owner, repo, forgejo_sdk.ListRepoActionVariablesOption{})
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(variables)
}

func variableGetAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("variable name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)

	if err := doGetActionVariable(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First()); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doGetActionVariable fetches one action variable. Extracted for testing.
func doGetActionVariable(out output.OutputService, svc shared.ForgejoService, owner, repo, name string) error {
	variable, err := svc.GetRepoActionVariable(owner, repo, name)
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(variable)
}

func variableSetAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("variable name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doSetActionVariable(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First(), cmd.String("data")); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doSetActionVariable creates an action variable. Extracted for testing.
func doSetActionVariable(out output.OutputService, svc shared.ForgejoService, owner, repo, name, data string) error {
	if err := svc.CreateRepoActionVariable(owner, repo, name, models.CreateVariableOption{
		Value: &data,
	}); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Set action variable %s", name))
}

func variableUpdateAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("variable name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doUpdateActionVariable(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First(), cmd.String("data")); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doUpdateActionVariable updates an action variable. Extracted for testing.
func doUpdateActionVariable(out output.OutputService, svc shared.ForgejoService, owner, repo, name, data string) error {
	if err := svc.UpdateRepoActionVariable(owner, repo, name, models.UpdateVariableOption{
		Value: &data,
	}); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Updated action variable %s", name))
}

func variableDeleteAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("variable name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doDeleteActionVariable(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First()); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doDeleteActionVariable deletes an action variable. Extracted for testing.
func doDeleteActionVariable(out output.OutputService, svc shared.ForgejoService, owner, repo, name string) error {
	if err := svc.DeleteRepoActionVariable(owner, repo, name); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Deleted action variable %s", name))
}
