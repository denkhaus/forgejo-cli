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

// CreateCmd returns the issue create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:  "create",
		Usage: "Create a new issue",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:     "title",
				Usage:    "Issue title",
				Required: true,
			},
			&cli.StringFlag{
				Name:  "body",
				Usage: "Issue body/description",
			},
			&cli.StringFlag{
				Name:  "label",
				Usage: "Labels to add (comma-separated)",
			},
			&cli.StringFlag{
				Name:  "assignee",
				Usage: "Assignee username",
			},
		},
		Action: createAction,
	}
}

func createAction(ctx context.Context, cmd *cli.Command) error {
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

	opts := forgejo_sdk.CreateIssueOption{
		Title: cmd.String("title"),
		Body:  cmd.String("body"),
	}

	if assignee := cmd.String("assignee"); assignee != "" {
		opts.Assignees = []string{assignee}
	}

	issue, err := forgejoSvc.CreateIssue(owner, repo, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(issue)
	}

	outputSvc.PrintSuccess(fmt.Sprintf("Created issue #%d: %s", issue.Index, issue.Title))
	return nil
}
