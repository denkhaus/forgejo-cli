package issue

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ReopenCmd returns the issue reopen command.
func ReopenCmd() *cli.Command {
	return &cli.Command{
		Name:      "reopen",
		Aliases:   []string{"open"},
		Usage:     "Reopen a closed issue",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:  "comment",
				Usage: "Add a comment when reopening",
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

	// Add comment if provided
	if comment := cmd.String("comment"); comment != "" {
		_, err := forgejoSvc.CreateIssueComment(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, forgejo_sdk.CreateIssueCommentOption{
			Body: comment,
		})
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
	}

	// Reopen the issue
	state := forgejo_sdk.StateOpen
	opts := forgejo_sdk.EditIssueOption{
		State: &state,
	}

	issue, err := forgejoSvc.UpdateIssue(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(map[string]any{
		"status":  "success",
		"action":  "reopened",
		"num":     issue.Index,
		"title":   issue.Title,
		"state":   string(issue.State),
		"message": "Reopened issue",
	})
}
