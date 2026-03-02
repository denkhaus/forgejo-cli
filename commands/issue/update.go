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

// UpdateCmd returns the issue update command.
func UpdateCmd() *cli.Command {
	return &cli.Command{
		Name:      "update",
		Usage:     "Update an issue",
		Aliases:   []string{"edit"},
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "repo",
				Usage:   "Repository in owner/repo format",
				Sources: cli.EnvVars("FORGEJO_REPO"),
			},
			&cli.StringFlag{
				Name:  "title",
				Usage: "New issue title",
			},
			&cli.StringFlag{
				Name:  "body",
				Usage: "New issue body/description",
			},
			&cli.StringFlag{
				Name:  "assignee",
				Usage: "New assignee username",
			},
		},
		Action: updateAction,
	}
}

func updateAction(ctx context.Context, cmd *cli.Command) error {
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

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := forgejo_sdk.EditIssueOption{}

	if title := cmd.String("title"); title != "" {
		opts.Title = title
	}
	if body := cmd.String("body"); body != "" {
		opts.Body = &body
	}
	if assignee := cmd.String("assignee"); assignee != "" {
		opts.Assignees = []string{assignee}
	}

	issue, err := forgejoSvc.UpdateIssue(owner, repo, index, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(issue)
	}

	outputSvc.PrintSuccess(fmt.Sprintf("Updated issue #%d", issue.Index))
	return nil
}
