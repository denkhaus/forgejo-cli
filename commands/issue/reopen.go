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

// ReopenCmd returns the issue reopen command.
func ReopenCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Reopen,
		Aliases:   []string{constants.StateOpen},
		Usage:     "Reopen a closed issue",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:  "comment",
				Usage: "Add a comment when reopening",
			},
			&cli.StringFlag{
				Name:  "comment-file",
				Usage: "Read the reopening comment from a file (use \"-\" for stdin)",
			},
		},
		Action: reopenAction,
	}
}

func reopenAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	comment, err := shared.ResolveContent(cmd, "comment", "comment-file")
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	return doReopen(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, comment)
}

// doReopen reopens a closed issue with an optional comment.
func doReopen(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, comment string) error {
	// Add comment if provided
	if comment != "" {
		_, err := forgejoSvc.CreateIssueComment(owner, repo, index, forgejo_sdk.CreateIssueCommentOption{
			Body: comment,
		})
		if err != nil {
			outputSvc.PrintError(err)
			return err
		}
	}

	// Reopen the issue
	state := forgejo_sdk.StateOpen
	opts := forgejo_sdk.EditIssueOption{
		State: &state,
	}

	issue, err := forgejoSvc.UpdateIssue(owner, repo, index, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return err
	}

	return outputSvc.Print(map[string]any{
		output.FieldStatus: output.FieldSuccess,
		Action:             "reopened",
		output.FieldNum:    issue.Index,
		output.FieldTitle:  issue.Title,
		output.FieldState:  string(issue.State),
		Message:            "Reopened issue",
	})
}
