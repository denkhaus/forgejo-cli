package issue

import (
	"context"
	"os"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CreateCmd returns the issue create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Create,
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
				Name:  "body-file",
				Usage: "Read issue body from a file (use \"-\" for stdin)",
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
	body, err := shared.ResolveContent(cmd, "body", "body-file")
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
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

	var labels []string
	if l := cmd.String("label"); l != "" {
		labels = strings.Split(l, ",")
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performCreate(cmd, owner, repo, title, body, labels, cmd.String("assignee"), forgejoSvc, outputSvc)
}

// performCreate creates an issue on the given repository and applies any
// requested labels (#36: the --label flag was previously ignored).
func performCreate(_ *cli.Command, owner, repo, title, body string, labels []string, assignee string, svc shared.ForgejoService, out output.OutputService) error {
	// Resolve label names→IDs up front (a no-op when no labels are given).
	// Resolving before create means an unknown label fails loudly here instead
	// of being silently skipped by Forgejo — and without leaving an orphan
	// issue behind (#70).
	labelIDs, lerr := shared.ResolveLabelIDs(owner, repo, labels, svc)
	if lerr != nil {
		out.PrintError(lerr)
		return cli.Exit("", 1)
	}

	opts := forgejo_sdk.CreateIssueOption{
		Title: title,
		Body:  body,
	}

	if assignee != "" {
		opts.Assignees = []string{assignee}
	}

	issue, err := svc.CreateIssue(owner, repo, opts)
	if err != nil {
		out.PrintError(err)
		return cli.Exit("", 1)
	}

	// CreateIssueOption has no Labels field, so apply labels in a second call.
	// Updated is intentionally left zero — the server stamps it (#37).
	if len(labelIDs) > 0 {
		issue.Labels, err = svc.AddIssueLabels(owner, repo, issue.Index, models.IssueLabelsOption{
			Labels: shared.ToAny(labelIDs),
		})
		if err != nil {
			out.PrintError(err)
			return cli.Exit("", 1)
		}
	}

	return out.Print(issue)
}
