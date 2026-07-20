package repo

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ListCmd returns the repo list command.

// ListCmd returns the repo list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
		Usage:   "List your repositories",
		Aliases: []string{"ls"},
		Flags: []cli.Flag{
			shared.AllFlag,
			&cli.IntFlag{
				Name:  "limit",
				Usage: "Maximum number of repos to list",
				Value: 5,
			},
			&cli.IntFlag{
				Name:  "page",
				Usage: "Page number (1-based)",
				Value: 1,
			},
		},
		Action: listAction,
	}
}

func listAction(ctx context.Context, cmd *cli.Command) error {
	limit := cmd.Int("limit")
	page := cmd.Int("page")
	fetchAll := cmd.Bool("all")

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performListRepos(outputSvc, forgejoSvc, limit, page, fetchAll)
}

// performListRepos fetches and prints repositories for the authenticated user.
// Supports both paginated and "fetch all" modes.
func performListRepos(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, limit, page int, fetchAll bool) error {
	opts := forgejo_sdk.ListReposOptions{
		ListOptions: forgejo_sdk.ListOptions{
			Page:     page,
			PageSize: limit,
		},
	}

	var repos []*models.Repository
	var err error
	if fetchAll {
		// Use PaginateAll to fetch all pages
		repos, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.Repository, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return forgejoSvc.ListRepos(opts)
		}, 50) // page size of 50
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
	} else {
		// Existing single-page logic
		repos, err = forgejoSvc.ListRepos(opts)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
	}

	return outputSvc.Print(repos)
}
