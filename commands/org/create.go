package org

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CreateCmd returns the org create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:  "create",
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

	org, err := forgejoSvc.CreateOrg(forgejo_sdk.CreateOrgOption{
		Name:        cmd.String("name"),
		FullName:    cmd.String("full-name"),
		Description: cmd.String("description"),
		Visibility:  forgejo_sdk.VisibleType(cmd.String("visibility")),
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(org)
}
