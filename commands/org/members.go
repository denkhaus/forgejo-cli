package org

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// MembersCmd returns the org members command.
func MembersCmd() *cli.Command {
	return &cli.Command{
		Name:      "members",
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

	members, err := forgejoSvc.ListOrgMembers(cmd.Args().First(), forgejo_sdk.ListOrgMembershipOption{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(members)
}
