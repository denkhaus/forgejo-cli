package repo

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CollaboratorsCmd returns the repo collaborators command group.
func CollaboratorsCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.Collaborators,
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
		Name:    constants.List,
		Aliases: []string{"ls"},
		Usage:   "List repository collaborators",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.ColorFlag,
		},
		Action: collaboratorsListAction,
	}
}

func collaboratorsAddCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Add,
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
		Name:      constants.Remove,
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
	output.ApplyOutput(cmd, outputSvc)

	return performListCollaborators(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo)
}

// performListCollaborators lists collaborators for a repository.
func performListCollaborators(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string) error {
	users, err := forgejoSvc.ListCollaborators(owner, repo, forgejo_sdk.ListCollaboratorsOptions{})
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

	username := cmd.Args().First()
	permission := cmd.String("permission")

	return performAddCollaborator(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, username, permission)
}

// performAddCollaborator adds a user as a collaborator to a repository.
func performAddCollaborator(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, username, permission string) error {
	opts := forgejo_sdk.AddCollaboratorOption{}
	if permission != "" {
		perm := forgejo_sdk.AccessMode(permission)
		opts.Permission = &perm
	}

	if err := forgejoSvc.AddCollaborator(owner, repo, username, opts); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Added collaborator %s", username))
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

	username := cmd.Args().First()

	return performRemoveCollaborator(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, username)
}

// performRemoveCollaborator removes a collaborator from a repository.
func performRemoveCollaborator(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, username string) error {
	if err := forgejoSvc.DeleteCollaborator(owner, repo, username); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Removed collaborator %s", username))
}
