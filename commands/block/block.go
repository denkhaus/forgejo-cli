// Package block provides block-related CLI commands for forgejo-cli.
package block

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// Command returns the block command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:  "block",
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
		Name:      "user",
		Usage:     "Block a user",
		ArgsUsage: "<username>",
		Action:    blockUserAction,
	}
}

func blockOrgCmd() *cli.Command {
	return &cli.Command{
		Name:      "org",
		Usage:     "Block a user from an organization",
		ArgsUsage: "<org> <username>",
		Action:    blockOrgAction,
	}
}

func unblockCmd() *cli.Command {
	return &cli.Command{
		Name:      "unblock",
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
		Name:    "list",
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

	if err := forgejoSvc.BlockUser(cmd.Args().First()); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Blocked %s", cmd.Args().First()))
}

func blockOrgAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() < 2 {
		return cli.Exit("usage: block org <org> <username>", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := forgejoSvc.BlockOrgUser(cmd.Args().Get(0), cmd.Args().Get(1)); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Blocked %s from %s", cmd.Args().Get(1), cmd.Args().Get(0)))
}

func unblockAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("username is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	username := cmd.Args().First()

	var err error
	if org := cmd.String("org"); org != "" {
		err = forgejoSvc.UnblockOrgUser(org, username)
	} else {
		err = forgejoSvc.UnblockUser(username)
	}
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Unblocked %s", username))
}

func listAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	if org := cmd.String("org"); org != "" {
		users, err := forgejoSvc.ListOrgBlockedUsers(org, forgejo_sdk.ListBlockedUsersOption{})
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
		return outputSvc.Print(users)
	}

	users, err := forgejoSvc.ListBlockedUsers(forgejo_sdk.ListBlockedUsersOption{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(users)
}
