package pr

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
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
		shared.AllFlag,
		&cli.IntFlag{
			Name:  "limit",
			Usage: "Maximum number of results to list",
			Value: 5,
		},
		&cli.IntFlag{
			Name:  "page",
			Usage: "Page number (1-based)",
			Value: 1,
		},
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
	applyOutput(cmd, outputSvc)

	return doListCommits(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, pageListOptions(cmd))
}

// doListCommits lists commits in a pull request.
func doListCommits(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, opts forgejo_sdk.ListOptions) error {
	commits, err := forgejoSvc.ListPRCommits(owner, repo, index, forgejo_sdk.ListPullRequestCommitsOptions{
		ListOptions: opts,
	})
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
	applyOutput(cmd, outputSvc)

	return doListFiles(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, pageListOptions(cmd))
}

// doListFiles lists changed files in a pull request.
func doListFiles(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, opts forgejo_sdk.ListOptions) error {
	files, err := forgejoSvc.ListPRFiles(owner, repo, index, forgejo_sdk.ListPullRequestFilesOptions{
		ListOptions: opts,
	})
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
	applyOutput(cmd, outputSvc)

	return doListReviews(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, pageListOptions(cmd))
}

// doListReviews lists reviews on a pull request.
func doListReviews(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, opts forgejo_sdk.ListOptions) error {
	reviews, err := forgejoSvc.ListPRReviews(owner, repo, index, forgejo_sdk.ListPullReviewsOptions{
		ListOptions: opts,
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(reviews)
}

// applyOutput applies --output/--fields from the command to the output service.
func applyOutput(cmd *cli.Command, outputSvc output.OutputService) {
	outputSvc.SetFormat(output.Format(cmd.String("output")))
	outputSvc.SetFields(output.ParseFields(cmd.String("fields")))
}

// pageListOptions builds ListOptions from the standard --page/--limit flags.
func pageListOptions(cmd *cli.Command) forgejo_sdk.ListOptions {
	return forgejo_sdk.ListOptions{
		Page:     cmd.Int("page"),
		PageSize: cmd.Int("limit"),
	}
}
