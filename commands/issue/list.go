package issue

import (
	"context"
	"fmt"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/forgejo"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/urfave/cli/v3"
)

// ListCmd returns the issue list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Usage:   "List issues in a repository",
		Aliases: []string{"ls"},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "repo",
				Usage:   "Repository in owner/repo format",
				Sources: cli.EnvVars("FORGEJO_REPO"),
			},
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
		},
		Action: listAction,
	}
}

func listAction(ctx context.Context, cmd *cli.Command) error {
	repoRef := cmd.String("repo")
	if repoRef == "" {
		return cli.Exit("repository is required (use --repo or FORGEJO_REPO)", 1)
	}

	owner, repo, err := parseRepoRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	state := forgejo_sdk.StateType(cmd.String("state"))
	limit := cmd.Int("limit")
	labels := cmd.String("label")

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService](ctx)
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

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(issues)
	}

	// Text output - minimal format
	for _, issue := range issues {
		status := "open"
		if string(issue.State) == "closed" {
			status = "closed"
		}
		outputSvc.Print(fmt.Sprintf("#%d\t%s\t[%s]\t%s", issue.Index, issue.Title, status, issue.User.UserName))
	}

	return nil
}

// parseRepoRef parses a repository reference in owner/repo format.
func parseRepoRef(ref string) (owner, repo string, err error) {
	parts := strings.Split(ref, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repository format: %s (expected owner/repo)", ref)
	}
	return parts[0], parts[1], nil
}
