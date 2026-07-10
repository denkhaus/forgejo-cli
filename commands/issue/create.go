package issue

import (
	"context"
	"os"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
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
				Name:  "title",
				Usage: "Issue title",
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
			&cli.BoolFlag{
				Name:  "interactive",
				Usage: "Prompt interactively for missing title and body",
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

	title := cmd.String("title")
	body := cmd.String("body")
	if cmd.Bool("interactive") {
		if title == "" {
			if t, perr := shared.Prompt(os.Stdin, os.Stderr, "Title: "); perr == nil {
				title = t
			}
		}
		if body == "" {
			if b, perr := shared.Prompt(os.Stdin, os.Stderr, "Body: "); perr == nil {
				body = b
			}
		}
	}
	if title == "" {
		return cli.Exit("title is required (use --title or --interactive)", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := forgejo_sdk.CreateIssueOption{
		Title: title,
		Body:  body,
	}

	if assignee := cmd.String("assignee"); assignee != "" {
		opts.Assignees = []string{assignee}
	}

	issue, err := forgejoSvc.CreateIssue(owner, repo, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(issue)
}
