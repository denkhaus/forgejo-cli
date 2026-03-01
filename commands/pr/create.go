package pr

import (
	"context"
	"fmt"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/forgejo"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/urfave/cli/v3"
)

// CreateCmd returns the pr create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:  "create",
		Usage: "Create a new pull request",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "repo",
				Usage:   "Repository in owner/repo format",
				Sources: cli.EnvVars("FORGEJO_REPO"),
			},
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

	owner, repo, err := parseRepoRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService](ctx)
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
				_, err := forgejoSvc.AddIssueLabels(owner, repo, pr.Index, models.IssueLabelsOption{
					Labels: []any{label},
				})
				if err != nil {
					outputSvc.Print(fmt.Sprintf("Warning: Failed to add label '%s': %v", label, err))
				}
			}
		}
	}

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(pr)
	}

	outputSvc.PrintSuccess(fmt.Sprintf("Created PR #%d: %s", pr.Index, pr.Title))
	return nil
}
