// Package block provides block-related CLI commands for forgejo-cli.
package block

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

// Command returns the block command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:  constants.Block,
		Usage: "Manage blocked users",
		Commands: []*cli.Command{
			blockUserCmd(),
			blockOrgCmd(),
			unblockCmd(),
			listCmd(),
		},
	}
}

func blockUserCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.User,
		Usage:     "Block a user",
		ArgsUsage: "<username>",
		Action:    blockUserAction,
	}
}

func blockOrgCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Org,
		Usage:     "Block a user from an organization",
		ArgsUsage: "<org> <username>",
		Action:    blockOrgAction,
	}
}

func unblockCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Unblock,
		Usage:     "Unblock a user",
		ArgsUsage: "<username>",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "org", Usage: "Organization scope (omit for personal block)"},
		},
		Action: unblockAction,
	}
}

func listCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
		Aliases: []string{"ls"},
		Usage:   "List blocked users",
		Flags: []cli.Flag{
			shared.OutputFlag,
			&cli.StringFlag{Name: "org", Usage: "Organization scope (omit for personal blocks)"},
		},
		Action: listAction,
	}
}

func blockUserAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("username is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doBlockUser(outputSvc, forgejoSvc, cmd.Args().First()); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doBlockUser blocks a user. Extracted for testing.
func doBlockUser(out output.OutputService, svc shared.ForgejoService, username string) error {
	if err := svc.BlockUser(username); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Blocked %s", username))
}

func blockOrgAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() < 2 {
		return cli.Exit("usage: block org <org> <username>", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doBlockOrg(outputSvc, forgejoSvc, cmd.Args().Get(0), cmd.Args().Get(1)); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doBlockOrg blocks a user from an organization. Extracted for testing.
func doBlockOrg(out output.OutputService, svc shared.ForgejoService, org, username string) error {
	if err := svc.BlockOrgUser(org, username); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Blocked %s from %s", username, org))
}

func unblockAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("username is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	username := cmd.Args().First()
	org := cmd.String("org")

	if err := doUnblockUser(outputSvc, forgejoSvc, username, org); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doUnblockUser unblocks a user, optionally scoped to an organization. Extracted for testing.
func doUnblockUser(out output.OutputService, svc shared.ForgejoService, username, org string) error {
	var err error
	if org != "" {
		err = svc.UnblockOrgUser(org, username)
	} else {
		err = svc.UnblockUser(username)
	}
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Unblocked %s", username))
}

func listAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	if err := doListBlockedUsers(outputSvc, forgejoSvc, cmd.String("org")); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListBlockedUsers lists blocked users, optionally scoped to an organization. Extracted for testing.
func doListBlockedUsers(out output.OutputService, svc shared.ForgejoService, org string) error {
	var users any
	var err error

	if org != "" {
		users, err = svc.ListOrgBlockedUsers(org, forgejo_sdk.ListBlockedUsersOption{})
	} else {
		users, err = svc.ListBlockedUsers(forgejo_sdk.ListBlockedUsersOption{})
	}

	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(users)
}
