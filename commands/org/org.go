// Package org provides organization-related CLI commands for forgejo-cli.
package org

import (
	"context"
	"fmt"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// Command returns the org command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:    "org",
		Aliases: []string{"organization"},
		Usage:   "Manage organizations",
		Commands: []*cli.Command{
			ListCmd(),
			ShowCmd(),
			CreateCmd(),
			DeleteCmd(),
			RenameCmd(),
			ReposCmd(),
			MembersCmd(),
			TeamsCmd(),
			ActionsCmd(),
		},
	}
}

// ShowCmd returns the org show command.
func ShowCmd() *cli.Command {
	return &cli.Command{
		Name:      "show",
		Usage:     "Show organization information",
		ArgsUsage: "<org>",
		Action:    showAction,
	}
}

// DeleteCmd returns the org delete command.
func DeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      "delete",
		Aliases:   []string{"rm"},
		Usage:     "Delete an organization",
		ArgsUsage: "<org>",
		Action:    deleteAction,
	}
}

// RenameCmd returns the org rename command.
func RenameCmd() *cli.Command {
	return &cli.Command{
		Name:      "rename",
		Usage:     "Rename an organization",
		ArgsUsage: "<org>",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "new-name", Usage: "New organization name", Required: true},
		},
		Action: renameAction,
	}
}

func showAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("organization name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	org, err := forgejoSvc.GetOrg(cmd.Args().First())
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(org)
}

func deleteAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("organization name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	name := cmd.Args().First()

	if err := forgejoSvc.DeleteOrg(name); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted organization %s", name))
}

func renameAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("organization name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	newName := cmd.String("new-name")
	if err := forgejoSvc.RenameOrg(cmd.Args().First(), models.RenameOrgOption{NewName: &newName}); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Renamed organization to %s", newName))
}
