package org

import (
	"context"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	forgejo_sdk "github.com/denkhaus/forgejo-sdk/forgejo/v2"
	"github.com/urfave/cli/v3"
)

// MembersCmd returns the org members command.
func MembersCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Members,
		Aliases:   []string{"users"},
		Usage:     "List members of an organization",
		ArgsUsage: "<org>",
		Action:    membersAction,
	}
}

func membersAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("organization name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performListOrgMembers(outputSvc, forgejoSvc, cmd.Args().First())
}

// performListOrgMembers lists members of an organization.
func performListOrgMembers(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org string) error {
	members, err := forgejoSvc.ListOrgMembers(org, forgejo_sdk.ListOrgMembershipOption{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(members)
}
