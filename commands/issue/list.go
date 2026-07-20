package issue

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

// ListCmd returns the issue list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
		Usage:   "List issues in a repository",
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
				Usage: "Maximum number of issues to list",
				Value: 5,
			},
			&cli.IntFlag{
				Name:  "page",
				Usage: "Page number (1-based)",
				Value: 1,
			},
			&cli.StringFlag{
				Name:  "label",
				Usage: "Filter by label (comma-separated)",
			},
			&cli.BoolFlag{
				Name:  "no-blockers",
				Usage: "Only show issues with no open dependencies",
			},
			&cli.StringFlag{
				Name:  "has-label",
				Usage: "Only show issues that have this label",
			},
			&cli.StringFlag{
				Name:  "missing-label",
				Usage: "Only show issues that do NOT have this label",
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
	labels := cmd.String("label")
	noBlockers := cmd.Bool("no-blockers")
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

	// Parse fields flag
	fieldsStr := cmd.String("fields")
	fields := output.ParseFields(fieldsStr)
	outputSvc.SetFields(fields)

	opts := forgejo_sdk.ListIssueOption{
		ListOptions: forgejo_sdk.ListOptions{
			Page:     page,
			PageSize: limit,
		},
		State: state,
	}

	if labels != "" {
		opts.Labels = []string{labels}
	}

	// Server-side search (issues only)
	if search != "" {
		opts.KeyWord = search
	}

	var issues []*models.Issue
	if fetchAll {
		// Use PaginateAll to fetch all pages
		issues, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.Issue, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return forgejoSvc.ListIssues(owner, repo, opts)
		}, 50) // page size of 50
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
	} else {
		// Existing single-page logic
		issues, err = forgejoSvc.ListIssues(owner, repo, opts)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
	}

	// Apply label filters
	if hasLabel != "" || missingLabel != "" {
		issues = filterByLabels(issues, hasLabel, missingLabel)
	}

	// Apply dependency filter
	if noBlockers {
		issues, err = filterNoBlockers(forgejoSvc, owner, repo, issues)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
	}

	// Apply author filter (client-side)
	if author != "" {
		issues = filterByAuthor(issues, author)
	}

	return outputSvc.PrintIssues(issues)
}

// filterByLabels filters issues by has-label and missing-label criteria.
func filterByLabels(issues []*models.Issue, hasLabel, missingLabel string) []*models.Issue {
	var result []*models.Issue

	for _, issue := range issues {
		labelNames := shared.Labels2LabelNames(issue.Labels)

		// Check has-label requirement
		if hasLabel != "" && !slices.Contains(labelNames, hasLabel) {
			continue
		}

		// Check missing-label requirement
		if missingLabel != "" && slices.Contains(labelNames, missingLabel) {
			continue
		}

		result = append(result, issue)
	}

	return result
}

// filterNoBlockers filters out issues that have open dependencies.
func filterNoBlockers(svc shared.ForgejoService, owner, repo string, issues []*models.Issue) ([]*models.Issue, error) {
	var result []*models.Issue

	for _, issue := range issues {
		// Get dependencies for this issue
		blockedBy, err := svc.ListIssueDependencies(owner, repo, issue.Index, forgejo_sdk.ListDependenciesOptions{})
		if err != nil {
			return nil, err
		}

		// Check if any blocking dependency is still open
		hasOpenBlocker := false
		for _, dep := range blockedBy {
			if strings.ToLower(string(dep.State)) == constants.StateOpen {
				hasOpenBlocker = true
				break
			}
		}

		if !hasOpenBlocker {
			result = append(result, issue)
		}
	}

	return result, nil
}

// filterByAuthor filters issues by author username.
func filterByAuthor(issues []*models.Issue, author string) []*models.Issue {
	var result []*models.Issue
	for _, issue := range issues {
		if issue.User != nil && issue.User.UserName == author {
			result = append(result, issue)
		}
	}
	return result
}
