package org

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ListCmd returns the org list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Aliases: []string{"ls"},
		Usage:   "List organizations you are a member of",
		Flags: []cli.Flag{
			shared.OutputFlag,
			shared.AllFlag,
			shared.LimitFlag(5),
			shared.PageFlag(),
		},
		Action: listAction,
	}
}

func listAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	orgs, err := forgejoSvc.ListOrgs(forgejo_sdk.ListOrgsOptions{
		ListOptions: forgejo_sdk.ListOptions{
			Page:     cmd.Int("page"),
			PageSize: cmd.Int("limit"),
		},
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(orgs)
}
