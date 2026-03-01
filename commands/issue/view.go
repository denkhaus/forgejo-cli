package issue

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/forgejo"
	"github.com/denkhaus/forgejo-cli/internal/output"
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
			&cli.StringFlag{
				Name:    "repo",
				Usage:   "Repository in owner/repo format",
				Sources: cli.EnvVars("FORGEJO_REPO"),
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
		return cli.Exit("issue number is required", 1)
	}

	repoRef := cmd.String("repo")
	if repoRef == "" {
		return cli.Exit("repository is required (use --repo or FORGEJO_REPO)", 1)
	}

	owner, repo, err := parseRepoRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	index, err := parseIndex(cmd.Args().First())
	if err != nil {
		return cli.Exit("invalid issue number", 1)
	}

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService]()
	outputSvc := di.MustInvoke[output.OutputService]()

	issue, err := forgejoSvc.GetIssue(owner, repo, index)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(issue)
	}

	// Text output - minimal format
	status := "open"
	if issue.State == "closed" {
		status = "closed"
	}
	outputSvc.Print(fmt.Sprintf("Issue #%d: %s", issue.Index, issue.Title))
	outputSvc.Print(fmt.Sprintf("Status: %s | Author: %s", status, issue.User.UserName))
	if issue.Body != "" {
		outputSvc.Print("")
		outputSvc.Print(issue.Body)
	}

	// Show comments if requested
	if cmd.Bool("comments") {
		comments, err := forgejoSvc.ListIssueComments(owner, repo, index, forgejo_sdk.ListIssueCommentOptions{})
		if err == nil && len(comments) > 0 {
			outputSvc.Print("")
			outputSvc.Print("--- Comments ---")
			for _, c := range comments {
				outputSvc.Print(fmt.Sprintf("%s: %s", c.User.UserName, c.Body))
			}
		}
	}

	return nil
}
