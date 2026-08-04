package pr

import (
	"context"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CreateCmd returns the pr create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Create,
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
				Name:  "body-file",
				Usage: "Read PR body from a file (use \"-\" for stdin)",
			},
			&cli.StringFlag{
				Name:     "head",
				Usage:    "Head branch (source)",
				Required: true,
			},
			&cli.StringFlag{
				Name:  "base",
				Usage: "Base branch (target)",
				Value: constants.Main,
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
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	var labels []string
	if l := cmd.String("label"); l != "" {
		labels = strings.Split(l, ",")
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	body, err := shared.ResolveContent(cmd, "body", "body-file")
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	return performCreate(cmdCtx.Owner, cmdCtx.Repo, cmd.String("title"), body, cmd.String("head"), cmd.String("base"), labels, forgejoSvc, outputSvc)
}

// performCreate creates a pull request and applies any requested labels.
//
// Labels are resolved to IDs client-side so an unknown name fails loudly
// instead of being silently dropped: the previous implementation passed label
// names and swallowed both the resolution and the AddIssueLabels error (#70).
func performCreate(owner, repo, title, body, head, base string, labels []string, svc shared.ForgejoService, out output.OutputService) error {
	// Resolve label names→IDs up front (a no-op when no labels are given).
	// Resolving before create means an unknown label fails loudly here instead
	// of being silently dropped — and without leaving an orphan PR behind. The
	// previous implementation passed names and swallowed the error (#70).
	labelIDs, lerr := shared.ResolveLabelIDs(owner, repo, labels, svc)
	if lerr != nil {
		out.PrintError(lerr)
		return cli.Exit("", 1)
	}

	opts := forgejo_sdk.CreatePullRequestOption{
		Title: title,
		Body:  body,
		Head:  head,
		Base:  base,
	}

	pr, err := svc.CreatePullRequest(owner, repo, opts)
	if err != nil {
		out.PrintError(err)
		return cli.Exit("", 1)
	}

	// CreatePullRequestOption has no Labels field, so apply labels in a second
	// call. PRs share the issues label endpoint, so the PR index works here.
	if len(labelIDs) > 0 {
		if _, err := svc.AddIssueLabels(owner, repo, pr.Index, models.IssueLabelsOption{
			Labels: shared.ToAny(labelIDs),
		}); err != nil {
			out.PrintError(err)
			return cli.Exit("", 1)
		}
	}

	return out.Print(pr)
}
