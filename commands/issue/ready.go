package issue

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// issueStatus represents an issue with its dependency status.
type issueStatus struct {
	Num   int64   `json:"num"`
	Title string  `json:"title"`
	Deps  []int64 `json:"deps,omitempty"`
}

// ReadyCmd returns the issue ready command.
func ReadyCmd() *cli.Command {
	return &cli.Command{
		Name:    "ready",
		Usage:   "Show issues ready to work on (no open dependencies)",
		Aliases: []string{"rd"},
		Flags: []cli.Flag{
			shared.RepoFlag,
		},
		Action: readyAction,
	}
}

func readyAction(ctx context.Context, cmd *cli.Command) error {
	repoRef := cmd.String("repo")
	if repoRef == "" {
		return cli.Exit("repository is required (use --repo or FORGEJO_REPO)", 1)
	}

	owner, repo, err := shared.ParseRepoRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	// List all open issues
	issues, err := forgejoSvc.ListIssues(owner, repo, forgejo_sdk.ListIssueOption{
		State: forgejo_sdk.StateOpen,
		ListOptions: forgejo_sdk.ListOptions{
			PageSize: 100,
		},
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Categorize issues by their dependency status
	readyIssues, blockedIssues, err := categorizeIssuesByDeps(forgejoSvc, owner, repo, issues)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(map[string]any{
		"ready":   readyIssues,
		"blocked": blockedIssues,
	})
}

// categorizeIssuesByDeps categorizes issues into "ready" (no open blockers)
// and "blocked" (has open blockers). Only OPEN dependencies are considered
// blocking - closed dependencies are ignored.
//
// This implements issue #31: Issues with all dependencies closed should appear
// in the "ready" list, not the "blocked" list.
func categorizeIssuesByDeps(
	svc shared.ForgejoService,
	owner, repo string,
	issues []*models.Issue,
) (ready, blocked []issueStatus, err error) {
	for _, issue := range issues {
		// Get the full list of dependencies (includes state info)
		deps, err := svc.ListIssueDependencies(owner, repo, issue.Index, forgejo_sdk.ListDependenciesOptions{})
		if err != nil {
			// If we can't get dependencies, treat as potentially blocked
			blocked = append(blocked, issueStatus{
				Num:   issue.Index,
				Title: issue.Title,
				Deps:  nil,
			})
			continue
		}

		// Filter to only OPEN dependencies - closed deps don't block
		var openBlockers []int64
		for _, dep := range deps {
			if dep.State == models.StateType(forgejo_sdk.StateOpen) {
				openBlockers = append(openBlockers, dep.Index)
			}
		}

		if len(openBlockers) == 0 {
			ready = append(ready, issueStatus{
				Num:   issue.Index,
				Title: issue.Title,
				Deps:  []int64{},
			})
		} else {
			blocked = append(blocked, issueStatus{
				Num:   issue.Index,
				Title: issue.Title,
				Deps:  openBlockers,
			})
		}
	}

	return ready, blocked, nil
}
