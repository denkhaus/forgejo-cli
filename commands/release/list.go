package release

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ListCmd returns the release list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
		Aliases: []string{"ls"},
		Usage:   "List releases in a repository",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.FieldsFlag,
			shared.ColorFlag,
			shared.AllFlag,
			shared.LimitFlag(5),
			shared.PageFlag(),
		},
		Action: listAction,
	}
}

func listAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)

	page := cmd.Int("page")
	limit := cmd.Int("limit")

	return performListReleases(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, page, limit)
}

// performListReleases lists releases for a repository.
func performListReleases(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, page, limit int) error {
	rs, err := forgejoSvc.ListReleases(owner, repo, forgejo_sdk.ListReleasesOptions{
		ListOptions: forgejo_sdk.ListOptions{
			Page:     page,
			PageSize: limit,
		},
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintReleases(rs)
}
