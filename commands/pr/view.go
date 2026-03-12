package pr

import (
	"context"

	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ViewCmd returns the pr view command.
func ViewCmd() *cli.Command {
	return &cli.Command{
		Name:      "view",
		Usage:     "View a pull request",
		Aliases:   []string{"v"},
		ArgsUsage: "<pr-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			&cli.BoolFlag{
				Name:  "with-commits",
				Usage: "Include commits in the response",
			},
			&cli.BoolFlag{
				Name:  "with-files",
				Usage: "Include changed files in the response",
			},
			&cli.BoolFlag{
				Name:  "with-comments",
				Usage: "Include comments in the response",
			},
			&cli.BoolFlag{
				Name:  "review-summary",
				Usage: "Show aggregated review state",
			},
		},
		Action: viewAction,
	}
}

func viewAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("PR number is required", 1)
	}

	repoRef := cmd.String("repo")
	if repoRef == "" {
		return cli.Exit("repository is required (use --repo or FORGEJO_REPO)", 1)
	}

	owner, repo, err := shared.ParseRepoRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	index, err := shared.ParseIndex(cmd.Args().First())
	if err != nil {
		return cli.Exit("invalid PR number", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	// Set output format
	outputFormat := output.Format(cmd.String("output"))
	outputSvc.SetFormat(outputFormat)

	includeCommits := cmd.Bool("with-commits")
	includeFiles := cmd.Bool("with-files")
	includeComments := cmd.Bool("with-comments")
	reviewSummary := cmd.Bool("review-summary")

	return printPRView(outputSvc, forgejoSvc, owner, repo, index, includeCommits, includeFiles, includeComments, reviewSummary)
}

// printPRView fetches and prints PR details with optional data.
func printPRView(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, includeCommits, includeFiles, includeComments, reviewSummary bool) error {
	// Note: We don't fetch full reviews via GetPRDetailed because:
	// - For --review-summary, GetReviewSummary fetches and aggregates them separately
	// - There's no --with-reviews flag to include full review data
	// This avoids a redundant API call.
	detailed, err := forgejoSvc.GetPRDetailed(owner, repo, index, includeCommits, includeFiles, includeComments, false)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	pr := detailed.PullRequest

	// Build typed response
	result := shared.PRViewResponse{
		Num:       pr.Index,
		Title:     pr.Title,
		State:     string(pr.State),
		Body:      pr.Body,
		Merged:    pr.HasMerged,
		Mergeable: pr.Mergeable,
	}
	if pr.User != nil {
		result.Author = pr.User.UserName
	}
	if pr.Head != nil {
		result.Head = pr.Head.Ref
	}
	if pr.Base != nil {
		result.Base = pr.Base.Ref
	}

	// Include commits if requested
	if includeCommits && len(detailed.Commits) > 0 {
		result.Commits = shared.MapCommits(detailed.Commits)
	}

	// Include files if requested
	if includeFiles && len(detailed.Files) > 0 {
		result.Files = shared.MapFiles(detailed.Files)
	}

	// Include comments if requested
	if includeComments && len(detailed.Comments) > 0 {
		result.Comments = shared.MapComments(detailed.Comments)
	}

	// Include review summary if requested
	if reviewSummary {
		summary, err := forgejoSvc.GetReviewSummary(owner, repo, index)
		if err == nil {
			result.Reviews = summary
		}
	}

	return outputSvc.PrintPRView(result)
}
