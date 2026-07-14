package issue

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CommentCmd returns the issue comment command group.
func CommentCmd() *cli.Command {
	return &cli.Command{
		Name:  "comment",
		Usage: "Manage issue comments",
		Commands: []*cli.Command{
			commentAddCmd(),
			commentDeleteCmd(),
		},
	}
}

// commentAddCmd returns the comment add subcommand.
func commentAddCmd() *cli.Command {
	return &cli.Command{
		Name:      "add",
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
		Action: commentAddAction,
	}
}

// commentDeleteCmd returns the comment delete subcommand.
func commentDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      "delete",
		Aliases:   []string{"rm"},
		Usage:     "Delete an issue comment",
		ArgsUsage: "<comment-id>",
		Flags: []cli.Flag{
			shared.RepoFlag,
		},
		Action: commentDeleteAction,
	}
}

func commentAddAction(ctx context.Context, cmd *cli.Command) error {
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

	// Emit the canonical CommentResponse shape (consistent with `issue view`).
	return outputSvc.Print(shared.MapComments([]*models.Comment{comment})[0])
}

func commentDeleteAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := forgejoSvc.DeleteIssueComment(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess("Deleted comment " + cmd.Args().First())
}
