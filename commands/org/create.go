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

// CreateCmd returns the org create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Create,
		Usage: "Create an organization",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "name", Usage: "Organization name", Required: true},
			&cli.StringFlag{Name: "full-name", Usage: "Display name"},
			&cli.StringFlag{Name: "description", Usage: "Description"},
			&cli.StringFlag{Name: "visibility", Usage: "Visibility: public, limited, or private", Value: "public"},
		},
		Action: createAction,
	}
}

func createAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performCreateOrg(outputSvc, forgejoSvc, cmd.String("name"), cmd.String("full-name"), cmd.String("description"), cmd.String("visibility"))
}

// performCreateOrg creates an organization.
func performCreateOrg(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, name, fullName, description, visibility string) error {
	org, err := forgejoSvc.CreateOrg(forgejo_sdk.CreateOrgOption{
		Name:        name,
		FullName:    fullName,
		Description: description,
		Visibility:  forgejo_sdk.VisibleType(visibility),
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(org)
}
