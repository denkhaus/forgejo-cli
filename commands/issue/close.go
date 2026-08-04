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

// CloseCmd returns the issue close command.
func CloseCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Close,
		Aliases:   []string{"c"},
		Usage:     "Close an issue",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:  "comment",
				Usage: "Add a comment when closing",
			},
			&cli.StringFlag{
				Name:  "comment-file",
				Usage: "Read the closing comment from a file (use \"-\" for stdin)",
			},
		},
		Action: closeAction,
	}
}

func closeAction(ctx context.Context, cmd *cli.Command) error {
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
	return doClose(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, comment)
}

// doClose closes an issue with an optional comment.
func doClose(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, comment string) error {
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

	// Close the issue
	state := forgejo_sdk.StateClosed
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
		Action:             "closed",
		output.FieldNum:    issue.Index,
		output.FieldTitle:  issue.Title,
		output.FieldState:  string(issue.State),
		Message:            "Closed issue",
	})
}
