package pr

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CommentCmd returns the pr comment command.
func CommentCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Comment,
		Usage:     "Add a comment to a pull request",
		ArgsUsage: "<pr-number>",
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

	body, err := shared.ResolveContent(cmd, "body", "body-file")
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if body == "" {
		return cli.Exit("body is required (use --body or --body-file)", 1)
	}
	return doComment(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, body)
}

// doComment adds a comment to a pull request.
func doComment(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, body string) error {
	opts := forgejo_sdk.CreateIssueCommentOption{
		Body: body,
	}

	comment, err := forgejoSvc.CreateIssueComment(owner, repo, index, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(comment)
}
