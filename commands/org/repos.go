package org

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ReposCmd returns the org repos command.
func ReposCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Repos,
		Aliases:   []string{"rs"},
		Usage:     "List repositories owned by an organization",
		ArgsUsage: "<org>",
		Action:    reposAction,
	}
}

func reposAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("organization name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performListOrgRepos(outputSvc, forgejoSvc, cmd.Args().First())
}

// performListOrgRepos lists repositories for an organization.
func performListOrgRepos(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org string) error {
	repos, err := forgejoSvc.ListOrgRepos(org, forgejo_sdk.ListOrgReposOptions{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(repos)
}
