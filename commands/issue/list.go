package issue

import (
	"context"
	"slices"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ListCmd returns the issue list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Usage:   "List issues in a repository",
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
				Usage: "Maximum number of issues to list",
				Value: 20,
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
	labels := cmd.String("label")
	noBlockers := cmd.Bool("no-blockers")
	hasLabel := cmd.String("has-label")
	missingLabel := cmd.String("missing-label")

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := forgejo_sdk.ListIssueOption{
		ListOptions: forgejo_sdk.ListOptions{
			PageSize: limit,
		},
		State: state,
	}

	if labels != "" {
		opts.Labels = []string{labels}
	}

	issues, err := forgejoSvc.ListIssues(owner, repo, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Apply label filters
	if hasLabel != "" || missingLabel != "" {
		issues = filterByLabels(issues, hasLabel, missingLabel)
	}

	// Apply dependency filter
	if noBlockers {
		issues, err = filterNoBlockers(ctx, forgejoSvc, owner, repo, issues)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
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
func filterNoBlockers(_ context.Context, svc shared.ForgejoService, owner, repo string, issues []*models.Issue) ([]*models.Issue, error) {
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
			if strings.ToLower(string(dep.State)) == "open" {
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
