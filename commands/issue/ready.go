package issue

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/forgejo"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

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

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService](ctx)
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

	type issueStatus struct {
		number       int64
		title        string
		dependencies []int64
	}

	var readyIssues []issueStatus
	var blockedIssues []issueStatus

	// Check each issue for open dependencies
	for _, issue := range issues {
		deps, err := forgejoSvc.GetDependencies(owner, repo, issue.Index)
		if err != nil {
			// If we can't get dependencies, treat as potentially blocked
			blockedIssues = append(blockedIssues, issueStatus{
				number:       issue.Index,
				title:        issue.Title,
				dependencies: nil,
			})
			continue
		}

		if len(deps.BlockedBy) == 0 {
			readyIssues = append(readyIssues, issueStatus{
				number:       issue.Index,
				title:        issue.Title,
				dependencies: []int64{},
			})
		} else {
			blockedIssues = append(blockedIssues, issueStatus{
				number:       issue.Index,
				title:        issue.Title,
				dependencies: deps.BlockedBy,
			})
		}
	}

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(map[string]any{
			"ready":    readyIssues,
			"blocked":  blockedIssues,
		})
	}

	// Text output
	if len(readyIssues) > 0 {
		outputSvc.Print("Ready to work on:")
		for _, i := range readyIssues {
			outputSvc.Print(fmt.Sprintf("  #%d  %s", i.number, i.title))
		}
	} else {
		outputSvc.Print("No issues ready to work on.")
	}

	if len(blockedIssues) > 0 {
		outputSvc.Print("")
		outputSvc.Print("Blocked:")
		for _, i := range blockedIssues {
			if len(i.dependencies) > 0 {
				depsStr := fmt.Sprintf("%v", i.dependencies)
				outputSvc.Print(fmt.Sprintf("  #%d  %s  (blocked by: %s)", i.number, i.title, depsStr))
			} else {
				outputSvc.Print(fmt.Sprintf("  #%d  %s  (dependency check failed)", i.number, i.title))
			}
		}
	}

	return nil
}
