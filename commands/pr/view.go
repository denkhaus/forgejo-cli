package pr

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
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
			&cli.BoolFlag{
				Name:  "commits",
				Usage: "Show commits",
			},
			&cli.BoolFlag{
				Name:  "files",
				Usage: "Show changed files",
			},
			&cli.BoolFlag{
				Name:  "comments",
				Usage: "Show comments",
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

	pr, err := forgejoSvc.GetPullRequest(owner, repo, index)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Build response with optional data
	result := map[string]any{
		"num":       pr.Index,
		"title":     pr.Title,
		"state":     string(pr.State),
		"merged":    pr.HasMerged,
		"mergeable": pr.Mergeable,
		"author":    pr.User.UserName,
		"head":      pr.Head.Ref,
		"base":      pr.Base.Ref,
		"body":      pr.Body,
	}

	// Include commits if requested
	if cmd.Bool("commits") {
		commits, err := forgejoSvc.ListPRCommits(owner, repo, index, forgejo_sdk.ListPullRequestCommitsOptions{})
		if err == nil {
			result["commits"] = commits
		}
	}

	// Include files if requested
	if cmd.Bool("files") {
		files, err := forgejoSvc.ListPRFiles(owner, repo, index, forgejo_sdk.ListPullRequestFilesOptions{})
		if err == nil {
			result["files"] = files
		}
	}

	// Include comments if requested
	if cmd.Bool("comments") {
		comments, err := forgejoSvc.ListIssueComments(owner, repo, index, forgejo_sdk.ListIssueCommentOptions{})
		if err == nil {
			result["comments"] = comments
		}
	}

	return outputSvc.Print(result)
}
