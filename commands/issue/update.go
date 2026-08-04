package issue

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// UpdateCmd returns the issue update command.
func UpdateCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Update,
		Usage:     "Update an issue",
		Aliases:   []string{"edit"},
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:  "title",
				Usage: "New issue title",
			},
			&cli.StringFlag{
				Name:  "body",
				Usage: "New issue body/description",
			},
			&cli.StringFlag{
				Name:  "body-file",
				Usage: "Read new issue body from a file (use \"-\" for stdin)",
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
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	title := cmd.String("title")
	var body *string
	if cmd.IsSet("body") || cmd.IsSet("body-file") {
		b, err := shared.ResolveContent(cmd, "body", "body-file")
		if err != nil {
			return cli.Exit(err.Error(), 1)
		}
		body = &b
	}
	assignee := cmd.String("assignee")

	return doUpdate(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, title, body, assignee)
}

// doUpdate updates an issue with the provided fields. A nil body leaves the
// body unchanged; a non-nil body (incl. "") sends it, allowing a clear —
// matching pr update's partial-PATCH semantics.
func doUpdate(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, title string, body *string, assignee string) error {
	opts := forgejo_sdk.EditIssueOption{}

	if title != "" {
		opts.Title = title
	}
	if body != nil {
		opts.Body = body
	}
	if assignee != "" {
		opts.Assignees = []string{assignee}
	}

	issue, err := forgejoSvc.UpdateIssue(owner, repo, index, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return err
	}

	return outputSvc.Print(map[string]any{
		output.FieldStatus: output.FieldSuccess,
		Action:             "updated",
		output.FieldNum:    issue.Index,
		output.FieldTitle:  issue.Title,
		output.FieldState:  string(issue.State),
		Message:            "Issue updated",
	})
}
