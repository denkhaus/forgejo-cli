package issue

import (
	"context"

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
				Name:  "with-comments",
				Usage: "Include comments in the response",
			},
			&cli.BoolFlag{
				Name:  "with-deps",
				Usage: "Include dependencies in the response",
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

	includeComments := cmd.Bool("with-comments")
	includeDeps := cmd.Bool("with-deps")

	return printIssueView(outputSvc, forgejoSvc, owner, repo, index, includeComments, includeDeps)
}

// printIssueView fetches and prints issue details with optional comments and dependencies.
func printIssueView(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, includeComments, includeDeps bool) error {
	detailed, err := forgejoSvc.GetIssueDetailed(owner, repo, index, includeComments, includeDeps)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Build response with semi-compact keys
	result := map[string]any{
		"num":    detailed.Issue.Index,
		"title":  detailed.Issue.Title,
		"state":  string(detailed.Issue.State),
		"author": detailed.Issue.User.UserName,
		"body":   detailed.Issue.Body,
	}

	// Include labels if present
	if len(detailed.Issue.Labels) > 0 {
		result["labels"] = shared.Labels2LabelNames(detailed.Issue.Labels)
	}

	// Include comments if requested
	if includeComments && len(detailed.Comments) > 0 {
		result["comments"] = detailed.Comments
	}

	// Include dependencies if requested
	if includeDeps && detailed.Dependencies != nil {
		result["deps"] = detailed.Dependencies
	}

	return outputSvc.Print(result)
}
