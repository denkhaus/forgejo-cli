package issue

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CommentCmd returns the issue comment command group.
func CommentCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Comment,
		Usage: "Manage issue comments",
		Commands: []*cli.Command{
			commentAddCmd(),
			commentDeleteCmd(),
			commentListCmd(),
		},
	}
}

// commentAddCmd returns the comment add subcommand.
func commentAddCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Add,
		Usage:     "Add a comment to an issue",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:  "body",
				Usage: "Comment body",
			},
			&cli.StringFlag{
				Name:  "body-file",
				Usage: "Read comment body from a file (use \"-\" for stdin)",
			},
		},
		Action: commentAddAction,
	}
}

// commentDeleteCmd returns the comment delete subcommand.
func commentDeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Delete,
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

	body, err := shared.ResolveContent(cmd, "body", "body-file")
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if body == "" {
		return cli.Exit("body is required (use --body or --body-file)", 1)
	}
	return doAddComment(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, body)
}

// doAddComment adds a comment to an issue.
func doAddComment(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, body string) error {
	opts := forgejo_sdk.CreateIssueCommentOption{
		Body: body,
	}

	comment, err := forgejoSvc.CreateIssueComment(owner, repo, index, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return err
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

	commentID := cmdCtx.Index
	return doDeleteComment(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, commentID)
}

// doDeleteComment deletes an issue comment.
func doDeleteComment(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, commentID int64) error {
	if err := forgejoSvc.DeleteIssueComment(owner, repo, commentID); err != nil {
		outputSvc.PrintError(err)
		return err
	}

	return outputSvc.PrintSuccess("Deleted comment " + formatCommentID(commentID))
}

func formatCommentID(id int64) string {
	return fmt.Sprintf("#%d", id)
}

// commentListCmd returns the comment list subcommand.
func commentListCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.List,
		Aliases:   []string{"ls"},
		Usage:     "List comments on an issue or pull request",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.ColorFlag,
			shared.FieldsFlag,
			shared.AllFlag,
			shared.LimitFlag(5),
			shared.PageFlag(),
		},
		Action: commentListAction,
	}
}

func commentListAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	output.ApplyOutput(cmd, outputSvc)

	page := cmd.Int("page")
	limit := cmd.Int("limit")
	fetchAll := cmd.Bool("all")

	if err := doListIssueComments(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, page, limit, fetchAll); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListIssueComments lists comments on an issue or pull request. Extracted for
// testing. PRs share the issue-comments endpoint, so this works for both.
func doListIssueComments(out output.OutputService, svc shared.ForgejoService, owner, repo string, index int64, page, limit int, fetchAll bool) error {
	opts := forgejo_sdk.ListIssueCommentOptions{
		ListOptions: forgejo_sdk.ListOptions{Page: page, PageSize: limit},
	}

	var comments []*models.Comment
	var err error
	if fetchAll {
		comments, err = shared.PaginateAll(func(pageNum, pageSize int) ([]*models.Comment, error) {
			opts.Page = pageNum
			opts.PageSize = pageSize
			return svc.ListIssueComments(owner, repo, index, opts)
		}, 50)
	} else {
		comments, err = svc.ListIssueComments(owner, repo, index, opts)
	}
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintIssueComments(comments)
}
