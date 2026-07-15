// Package actions provides Actions/CI CLI commands for forgejo-cli.
package actions

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// Command returns the actions command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:  "actions",
		Usage: "Manage repository Actions (secrets, runs, runners)",
		Commands: []*cli.Command{
			secretListCmd(),
			secretSetCmd(),
			secretDeleteCmd(),
			runsCmd(),
			runnersCmd(),
		},
	}
}

func secretListCmd() *cli.Command {
	return &cli.Command{
		Name:    "secret-list",
		Aliases: []string{"secrets"},
		Usage:   "List repository action secrets",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
		},
		Action: secretListAction,
	}
}

func secretSetCmd() *cli.Command {
	return &cli.Command{
		Name:      "secret-set",
		Usage:     "Create or update a repository action secret",
		ArgsUsage: "<name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "data", Usage: "Secret value", Required: true},
		},
		Action: secretSetAction,
	}
}

func secretDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      "secret-delete",
		Aliases:   []string{"secret-rm"},
		Usage:     "Delete a repository action secret",
		ArgsUsage: "<name>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    secretDeleteAction,
	}
}

func secretListAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	secrets, err := forgejoSvc.ListRepoActionSecrets(cmdCtx.Owner, cmdCtx.Repo, forgejo_sdk.ListRepoActionSecretOption{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(secrets)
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

	if err := forgejoSvc.CreateRepoActionSecret(cmdCtx.Owner, cmdCtx.Repo, forgejo_sdk.CreateSecretOption{
		Name: cmd.Args().First(),
		Data: cmd.String("data"),
	}); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Set action secret %s", cmd.Args().First()))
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
	name := cmd.Args().First()

	if err := forgejoSvc.DeleteRepoActionSecret(cmdCtx.Owner, cmdCtx.Repo, name); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted action secret %s", name))
}
