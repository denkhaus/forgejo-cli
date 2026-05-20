package issue

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CloseCmd returns the issue close command.
func CloseCmd() *cli.Command {
	return &cli.Command{
		Name:      "close",
		Aliases:   []string{"c"},
		Usage:     "Close an issue",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:  "comment",
				Usage: "Add a comment when closing",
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

	// Close the issue
	state := forgejo_sdk.StateClosed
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
		"action":  "closed",
		"num":     issue.Index,
		"title":   issue.Title,
		"state":   string(issue.State),
		"message": "Closed issue",
	})
}
