package issue

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ViewCmd returns the issue view command.
func ViewCmd() *cli.Command {
	return &cli.Command{
		Name:      "view",
		Usage:     "View an issue",
		Aliases:   []string{"v"},
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.BoolFlag{
				Name:  "comments",
				Usage: "Show comments",
			},
			&cli.BoolFlag{
				Name:  "deps",
				Usage: "Show issue dependencies",
			},
		},
		Action: viewAction,
	}
}

func viewAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("issue number is required", 1)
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
		return cli.Exit("invalid issue number", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	issue, err := forgejoSvc.GetIssue(owner, repo, index)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Build response with optional data
	result := map[string]any{
		"num":    issue.Index,
		"title":  issue.Title,
		"state":  string(issue.State),
		"author": issue.User.UserName,
		"body":   issue.Body,
	}

	// Include comments if requested
	if cmd.Bool("comments") {
		comments, err := forgejoSvc.ListIssueComments(owner, repo, index, forgejo_sdk.ListIssueCommentOptions{})
		if err == nil {
			result["comments"] = comments
		}
	}

	// Include dependencies if requested
	if cmd.Bool("deps") {
		deps, err := forgejoSvc.ListIssueDependencies(owner, repo, index, forgejo_sdk.ListDependenciesOptions{})
		if err == nil {
			result["deps"] = deps
		}

		blockedBy, err := forgejoSvc.ListIssueBlockedBy(owner, repo, index)
		if err == nil {
			result["blocked_by"] = blockedBy
		}
	}

	return outputSvc.Print(result)
}
