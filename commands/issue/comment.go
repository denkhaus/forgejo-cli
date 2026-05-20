package issue

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CommentCmd returns the issue comment command.
func CommentCmd() *cli.Command {
	return &cli.Command{
		Name:      "comment",
		Usage:     "Add a comment to an issue",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:     "body",
				Usage:    "Comment body",
				Required: true,
			},
		},
		Action: commentAction,
	}
}

func commentAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := forgejo_sdk.CreateIssueCommentOption{
		Body: cmd.String("body"),
	}

	comment, err := forgejoSvc.CreateIssueComment(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(comment)
}
