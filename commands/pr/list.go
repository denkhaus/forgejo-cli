package pr

import (
	"context"
	"slices"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ListCmd returns the pr list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
		Usage:   "List pull requests in a repository",
		Aliases: []string{"ls"},
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.AllFlag,
			shared.OutputFlag,
			shared.FieldsFlag,
			shared.SearchFlag,
			shared.AuthorFlag,
			&cli.StringFlag{
				Name:  "state",
				Usage: "Filter by state (open, closed, all)",
				Value: constants.StateOpen,
			},
			&cli.IntFlag{
				Name:  "limit",
				Usage: "Maximum number of PRs to list",
				Value: 5,
			},
			&cli.IntFlag{
				Name:  "page",
				Usage: "Page number (1-based)",
				Value: 1,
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
	page := cmd.Int("page")
	mergeable := cmd.Bool("mergeable")
	hasLabel := cmd.String("has-label")
	missingLabel := cmd.String("missing-label")
	fetchAll := cmd.Bool("all")
	search := cmd.String("search")
	author := cmd.String("author")

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	// Set output format
	outputFormat := output.Format(cmd.String("output"))
	outputSvc.SetFormat(outputFormat)

	// Read fields flag (for future field filtering)
	_ = cmd.String("fields")

	opts := forgejo_sdk.ListPullRequestsOptions{
		ListOptions: forgejo_sdk.ListOptions{
			Page:     page,
			PageSize: limit,
		},
		State: state,
	}

	var prs []*models.PullRequest
	if fetchAll {
		// Use PaginateAll to fetch all pages
		prs, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.PullRequest, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return forgejoSvc.ListPullRequests(owner, repo, opts)
		}, 50) // page size of 50
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
	} else {
		// Existing single-page logic
		prs, err = forgejoSvc.ListPullRequests(owner, repo, opts)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
	}

	// Apply label filters
	if hasLabel != "" || missingLabel != "" {
		prs = filterPRsByLabels(prs, hasLabel, missingLabel)
	}

	// Apply mergeable filter
	if mergeable {
		prs = filterPRsByMergeable(prs)
	}

	// Apply search filter (client-side for PRs)
	if search != "" {
		prs = filterPRsBySearch(prs, search)
	}

	// Apply author filter (client-side)
	if author != "" {
		prs = filterPRsByAuthor(prs, author)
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

// filterPRsBySearch filters PRs by search term in title and body (client-side).
func filterPRsBySearch(prs []*models.PullRequest, search string) []*models.PullRequest {
	var result []*models.PullRequest
	searchLower := strings.ToLower(search)

	for _, pr := range prs {
		titleMatch := strings.Contains(strings.ToLower(pr.Title), searchLower)
		bodyMatch := pr.Body != "" && strings.Contains(strings.ToLower(pr.Body), searchLower)
		if titleMatch || bodyMatch {
			result = append(result, pr)
		}
	}

	return result
}

// filterPRsByAuthor filters PRs by author username.
func filterPRsByAuthor(prs []*models.PullRequest, author string) []*models.PullRequest {
	var result []*models.PullRequest
	for _, pr := range prs {
		if pr.User != nil && pr.User.UserName == author {
			result = append(result, pr)
		}
	}
	return result
}
