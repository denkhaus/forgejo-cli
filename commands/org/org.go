// Package org provides organization-related CLI commands for forgejo-cli.
package org

import (
	"context"
	"fmt"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// Command returns the org command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:    constants.Org,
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
		Name:      constants.Show,
		Usage:     "Show organization information",
		ArgsUsage: "<org>",
		Action:    showAction,
	}
}

// DeleteCmd returns the org delete command.
func DeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Delete,
		Aliases:   []string{"rm"},
		Usage:     "Delete an organization",
		ArgsUsage: "<org>",
		Action:    deleteAction,
	}
}

// RenameCmd returns the org rename command.
func RenameCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Rename,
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

	return performShowOrg(outputSvc, forgejoSvc, cmd.Args().First())
}

// performShowOrg shows organization information.
func performShowOrg(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, org string) error {
	orgInfo, err := forgejoSvc.GetOrg(org)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(orgInfo)
}

func deleteAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("organization name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performDeleteOrg(outputSvc, forgejoSvc, cmd.Args().First())
}

// performDeleteOrg deletes an organization.
func performDeleteOrg(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, name string) error {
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
	return performRenameOrg(outputSvc, forgejoSvc, cmd.Args().First(), newName)
}

// performRenameOrg renames an organization.
func performRenameOrg(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, name, newName string) error {
	if err := forgejoSvc.RenameOrg(name, models.RenameOrgOption{NewName: &newName}); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Renamed organization to %s", newName))
}
