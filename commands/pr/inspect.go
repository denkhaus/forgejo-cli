package pr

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

// prListFlags returns the common flags for PR inspection subcommands.
func prListFlags() []cli.Flag {
	return []cli.Flag{
		shared.RepoFlag,
		shared.OutputFlag,
		shared.FieldsFlag,
		shared.ColorFlag,
		shared.AllFlag,
		shared.LimitFlag(5),
		shared.PageFlag(),
	}
}

// CommitsCmd returns the pr commits command.
func CommitsCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Commits,
		Usage:     "List commits in a pull request",
		ArgsUsage: "<pr-number>",
		Flags:     prListFlags(),
		Action:    commitsAction,
	}
}

// FilesCmd returns the pr files command.
func FilesCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Files,
		Usage:     "List changed files in a pull request",
		ArgsUsage: "<pr-number>",
		Flags:     prListFlags(),
		Action:    filesAction,
	}
}

// ReviewsCmd returns the pr reviews command.
func ReviewsCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Reviews,
		Usage:     "List reviews on a pull request",
		ArgsUsage: "<pr-number>",
		Flags:     prListFlags(),
		Action:    reviewsAction,
	}
}

func commitsAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)

	return doListCommits(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, cmd.Int("page"), cmd.Int("limit"), cmd.Bool("all"))
}

// doListCommits lists commits in a pull request. When fetchAll is true,
// paginates across all pages; otherwise fetches a single page.
func doListCommits(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, page, limit int, fetchAll bool) error {
	opts := forgejo_sdk.ListPullRequestCommitsOptions{
		ListOptions: forgejo_sdk.ListOptions{Page: page, PageSize: limit},
	}

	var commits []*models.Commit
	var err error
	if fetchAll {
		commits, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.Commit, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return forgejoSvc.ListPRCommits(owner, repo, index, opts)
		}, shared.DefaultPaginationSize)
	} else {
		commits, err = forgejoSvc.ListPRCommits(owner, repo, index, opts)
	}
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(shared.MapCommits(commits))
}

func filesAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)

	return doListFiles(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, cmd.Int("page"), cmd.Int("limit"), cmd.Bool("all"))
}

// doListFiles lists changed files in a pull request. When fetchAll is true,
// paginates across all pages; otherwise fetches a single page.
func doListFiles(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, page, limit int, fetchAll bool) error {
	opts := forgejo_sdk.ListPullRequestFilesOptions{
		ListOptions: forgejo_sdk.ListOptions{Page: page, PageSize: limit},
	}

	var files []*models.ChangedFile
	var err error
	if fetchAll {
		files, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.ChangedFile, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return forgejoSvc.ListPRFiles(owner, repo, index, opts)
		}, shared.DefaultPaginationSize)
	} else {
		files, err = forgejoSvc.ListPRFiles(owner, repo, index, opts)
	}
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(shared.MapFiles(files))
}

func reviewsAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)

	return doListReviews(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, cmd.Int("page"), cmd.Int("limit"), cmd.Bool("all"))
}

// doListReviews lists reviews on a pull request. When fetchAll is true,
// paginates across all pages; otherwise fetches a single page.
func doListReviews(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, page, limit int, fetchAll bool) error {
	opts := forgejo_sdk.ListPullReviewsOptions{
		ListOptions: forgejo_sdk.ListOptions{Page: page, PageSize: limit},
	}

	var reviews []*models.PullReview
	var err error
	if fetchAll {
		reviews, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.PullReview, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return forgejoSvc.ListPRReviews(owner, repo, index, opts)
		}, shared.DefaultPaginationSize)
	} else {
		reviews, err = forgejoSvc.ListPRReviews(owner, repo, index, opts)
	}
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(reviews)
}
