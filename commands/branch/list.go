package branch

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

// ListCmd returns the branch list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
		Usage:   "List branches in a repository",
		Aliases: []string{"ls"},
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.AllFlag,
			&cli.IntFlag{
				Name:  "limit",
				Usage: "Maximum number of branches to list",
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
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	limit := cmd.Int("limit")
	page := cmd.Int("page")
	fetchAll := cmd.Bool("all")

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performListBranches(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, limit, page, fetchAll)
}

// performListBranches fetches and prints branches from a repository.
// Supports both paginated and "fetch all" modes.
func performListBranches(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, limit, page int, fetchAll bool) error {
	opts := forgejo_sdk.ListRepoBranchesOptions{
		ListOptions: forgejo_sdk.ListOptions{
			Page:     page,
			PageSize: limit,
		},
	}

	var branches []*models.Branch
	var err error
	if fetchAll {
		// Use PaginateAll to fetch all pages
		branches, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.Branch, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return forgejoSvc.ListBranches(owner, repo, opts)
		}, 50) // page size of 50
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
	} else {
		// Existing single-page logic
		branches, err = forgejoSvc.ListBranches(owner, repo, opts)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
	}

	return outputSvc.Print(branches)
}
