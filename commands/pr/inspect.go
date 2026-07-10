package pr

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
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
		Name:      "commits",
		Usage:     "List commits in a pull request",
		ArgsUsage: "<pr-number>",
		Flags:     prListFlags(),
		Action:    commitsAction,
	}
}

// FilesCmd returns the pr files command.
func FilesCmd() *cli.Command {
	return &cli.Command{
		Name:      "files",
		Usage:     "List changed files in a pull request",
		ArgsUsage: "<pr-number>",
		Flags:     prListFlags(),
		Action:    filesAction,
	}
}

// ReviewsCmd returns the pr reviews command.
func ReviewsCmd() *cli.Command {
	return &cli.Command{
		Name:      "reviews",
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

	commits, err := forgejoSvc.ListPRCommits(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, forgejo_sdk.ListPullRequestCommitsOptions{
		ListOptions: pageListOptions(cmd),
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

	files, err := forgejoSvc.ListPRFiles(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, forgejo_sdk.ListPullRequestFilesOptions{
		ListOptions: pageListOptions(cmd),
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

	reviews, err := forgejoSvc.ListPRReviews(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, forgejo_sdk.ListPullReviewsOptions{
		ListOptions: pageListOptions(cmd),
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
