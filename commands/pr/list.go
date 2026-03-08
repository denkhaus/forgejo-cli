package pr

import (
	"context"
	"slices"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ListCmd returns the pr list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Usage:   "List pull requests in a repository",
		Aliases: []string{"ls"},
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:  "state",
				Usage: "Filter by state (open, closed, all)",
				Value: "open",
			},
			&cli.IntFlag{
				Name:  "limit",
				Usage: "Maximum number of PRs to list",
				Value: 20,
			},
			&cli.BoolFlag{
				Name:  "mergeable",
				Usage: "Only show PRs that are mergeable",
			},
			&cli.StringFlag{
				Name:  "has-label",
				Usage: "Only show PRs that have this label",
			},
			&cli.StringFlag{
				Name:  "missing-label",
				Usage: "Only show PRs that do NOT have this label",
			},
		},
		Action: listAction,
	}
}

func listAction(ctx context.Context, cmd *cli.Command) error {
	repoRef := cmd.String("repo")
	if repoRef == "" {
		return cli.Exit("repository is required (use --repo or FORGEJO_REPO)", 1)
	}

	owner, repo, err := shared.ParseRepoRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	state := forgejo_sdk.StateType(cmd.String("state"))
	limit := cmd.Int("limit")
	mergeable := cmd.Bool("mergeable")
	hasLabel := cmd.String("has-label")
	missingLabel := cmd.String("missing-label")

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := forgejo_sdk.ListPullRequestsOptions{
		ListOptions: forgejo_sdk.ListOptions{
			PageSize: limit,
		},
		State: state,
	}

	prs, err := forgejoSvc.ListPullRequests(owner, repo, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Apply label filters
	if hasLabel != "" || missingLabel != "" {
		prs = filterPRsByLabels(prs, hasLabel, missingLabel)
	}

	// Apply mergeable filter
	if mergeable {
		prs = filterPRsByMergeable(prs)
	}

	return outputSvc.PrintPullRequests(prs)
}

// filterPRsByLabels filters PRs by has-label and missing-label criteria.
func filterPRsByLabels(prs []*models.PullRequest, hasLabel, missingLabel string) []*models.PullRequest {
	var result []*models.PullRequest

	for _, pr := range prs {
		labelNames := shared.Labels2LabelNames(pr.Labels)

		// Check has-label requirement
		if hasLabel != "" && !slices.Contains(labelNames, hasLabel) {
			continue
		}

		// Check missing-label requirement
		if missingLabel != "" && slices.Contains(labelNames, missingLabel) {
			continue
		}

		result = append(result, pr)
	}

	return result
}

// filterPRsByMergeable filters PRs to only include mergeable ones.
func filterPRsByMergeable(prs []*models.PullRequest) []*models.PullRequest {
	var result []*models.PullRequest

	for _, pr := range prs {
		if pr.Mergeable && !pr.HasMerged {
			result = append(result, pr)
		}
	}

	return result
}
