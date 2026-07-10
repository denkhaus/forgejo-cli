package org

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// TeamsCmd returns the org teams command group.
func TeamsCmd() *cli.Command {
	return &cli.Command{
		Name:  "teams",
		Usage: "Manage organization teams",
		Commands: []*cli.Command{
			teamsListCmd(),
			teamsMembersCmd(),
			teamsAddRepoCmd(),
		},
	}
}

func teamsListCmd() *cli.Command {
	return &cli.Command{
		Name:      "list",
		Aliases:   []string{"ls"},
		Usage:     "List teams in an organization",
		ArgsUsage: "<org>",
		Action:    teamsListAction,
	}
}

func teamsMembersCmd() *cli.Command {
	return &cli.Command{
		Name:      "members",
		Usage:     "List members of a team",
		ArgsUsage: "<org> <team>",
		Action:    teamsMembersAction,
	}
}

func teamsAddRepoCmd() *cli.Command {
	return &cli.Command{
		Name:      "add-repo",
		Usage:     "Add a repository to a team",
		ArgsUsage: "<org> <team> <owner/repo>",
		Action:    teamsAddRepoAction,
	}
}

func teamsListAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("organization name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	teams, err := forgejoSvc.ListOrgTeams(cmd.Args().First(), forgejo_sdk.ListTeamsOptions{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(teams)
}

func teamsMembersAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() < 2 {
		return cli.Exit("organization name and team are required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	teamID, err := resolveTeamID(forgejoSvc, cmd.Args().Get(0), cmd.Args().Get(1))
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	members, err := forgejoSvc.ListTeamMembers(teamID, forgejo_sdk.ListTeamMembersOptions{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(members)
}

func teamsAddRepoAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() < 3 {
		return cli.Exit("organization, team, and repository are required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	org := cmd.Args().Get(0)
	teamID, err := resolveTeamID(forgejoSvc, org, cmd.Args().Get(1))
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	repoOwner, repoName, err := shared.ParseRepoRef(cmd.Args().Get(2))
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	if err := forgejoSvc.AddTeamRepo(teamID, repoOwner, repoName); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Added repository %s/%s to team %d", repoOwner, repoName, teamID))
}

// resolveTeamID resolves a team identifier (numeric ID or name) within an
// organization to its numeric team ID.
func resolveTeamID(svc shared.ForgejoService, org, team string) (int64, error) {
	if id, err := shared.ParseIndex(team); err == nil {
		return id, nil
	}

	teams, err := svc.ListOrgTeams(org, forgejo_sdk.ListTeamsOptions{})
	if err != nil {
		return 0, err
	}
	for _, t := range teams {
		if t.Name == team {
			return t.ID, nil
		}
	}
	return 0, fmt.Errorf("team %q not found in organization %q", team, org)
}
