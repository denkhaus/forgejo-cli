package repo

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CollaboratorsCmd returns the repo collaborators command group.
func CollaboratorsCmd() *cli.Command {
	return &cli.Command{
		Name:    "collaborators",
		Aliases: []string{"collab"},
		Usage:   "Manage repository collaborators",
		Commands: []*cli.Command{
			collaboratorsListCmd(),
			collaboratorsAddCmd(),
			collaboratorsRemoveCmd(),
		},
	}
}

func collaboratorsListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Aliases: []string{"ls"},
		Usage:   "List repository collaborators",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
		},
		Action: collaboratorsListAction,
	}
}

func collaboratorsAddCmd() *cli.Command {
	return &cli.Command{
		Name:      "add",
		Usage:     "Add a collaborator",
		ArgsUsage: "<username>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "permission", Usage: "Permission: read, write, or admin"},
		},
		Action: collaboratorsAddAction,
	}
}

func collaboratorsRemoveCmd() *cli.Command {
	return &cli.Command{
		Name:      "remove",
		Aliases:   []string{"rm"},
		Usage:     "Remove a collaborator",
		ArgsUsage: "<username>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    collaboratorsRemoveAction,
	}
}

func collaboratorsListAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	applyRepoOutput(cmd, outputSvc)

	users, err := forgejoSvc.ListCollaborators(cmdCtx.Owner, cmdCtx.Repo, forgejo_sdk.ListCollaboratorsOptions{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(users)
}

func collaboratorsAddAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("username is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := forgejo_sdk.AddCollaboratorOption{}
	if p := cmd.String("permission"); p != "" {
		perm := forgejo_sdk.AccessMode(p)
		opts.Permission = &perm
	}

	if err := forgejoSvc.AddCollaborator(cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First(), opts); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Added collaborator %s", cmd.Args().First()))
}

func collaboratorsRemoveAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("username is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := forgejoSvc.DeleteCollaborator(cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First()); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Removed collaborator %s", cmd.Args().First()))
}
