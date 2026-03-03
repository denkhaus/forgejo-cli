package pr

import (
	"context"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CreateCmd returns the pr create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:  "create",
		Usage: "Create a new pull request",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:     "title",
				Usage:    "PR title",
				Required: true,
			},
			&cli.StringFlag{
				Name:  "body",
				Usage: "PR body/description",
			},
			&cli.StringFlag{
				Name:     "head",
				Usage:    "Head branch (source)",
				Required: true,
			},
			&cli.StringFlag{
				Name:  "base",
				Usage: "Base branch (target)",
				Value: "main",
			},
			&cli.StringFlag{
				Name:  "label",
				Usage: "Labels to add (comma-separated)",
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

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := forgejo_sdk.CreatePullRequestOption{
		Title: cmd.String("title"),
		Body:  cmd.String("body"),
		Head:  cmd.String("head"),
		Base:  cmd.String("base"),
	}

	pr, err := forgejoSvc.CreatePullRequest(owner, repo, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Add labels if specified
	if labels := cmd.String("label"); labels != "" {
		labelList := strings.Split(labels, ",")
		for _, label := range labelList {
			label = strings.TrimSpace(label)
			if label != "" {
				_, _ = forgejoSvc.AddIssueLabels(owner, repo, pr.Index, models.IssueLabelsOption{
					Labels: []any{label},
				})
			}
		}
	}

	return outputSvc.Print(pr)
}
