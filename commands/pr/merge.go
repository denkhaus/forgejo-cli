package pr

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/forgejo"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/urfave/cli/v3"
)

// MergeCmd returns the pr merge command.
func MergeCmd() *cli.Command {
	return &cli.Command{
		Name:      "merge",
		Usage:     "Merge a pull request",
		ArgsUsage: "<pr-number>",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "repo",
				Usage:   "Repository in owner/repo format",
				Sources: cli.EnvVars("FORGEJO_REPO"),
			},
			&cli.BoolFlag{
				Name:  "squash",
				Usage: "Squash commits when merging",
			},
			&cli.BoolFlag{
				Name:  "rebase",
				Usage: "Rebase commits when merging",
			},
			&cli.StringFlag{
				Name:  "commit-message",
				Usage: "Custom commit message",
			},
			&cli.BoolFlag{
				Name:  "delete-branch",
				Usage: "Delete branch after merging",
			},
			&cli.StringFlag{
				Name:  "comment",
				Usage: "Add a comment when merging",
			},
		},
		Action: mergeAction,
	}
}

func mergeAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("PR number is required", 1)
	}

	repoRef := cmd.String("repo")
	if repoRef == "" {
		return cli.Exit("repository is required (use --repo or FORGEJO_REPO)", 1)
	}

	owner, repo, err := parseRepoRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	index, err := parseIndex(cmd.Args().First())
	if err != nil {
		return cli.Exit("invalid PR number", 1)
	}

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	// Get PR info first (for branch name if deleting)
	pr, err := forgejoSvc.GetPullRequest(owner, repo, index)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Add comment if provided
	if comment := cmd.String("comment"); comment != "" {
		_, err := forgejoSvc.CreateIssueComment(owner, repo, index, forgejo_sdk.CreateIssueCommentOption{
			Body: comment,
		})
		if err != nil {
			outputSvc.Print(fmt.Sprintf("Warning: Failed to add comment: %v", err))
		}
	}

	// Determine merge style
	mergeStyle := forgejo_sdk.MergeStyleMerge
	if cmd.Bool("squash") {
		mergeStyle = forgejo_sdk.MergeStyleSquash
	} else if cmd.Bool("rebase") {
		mergeStyle = forgejo_sdk.MergeStyleRebase
	}

	opts := forgejo_sdk.MergePullRequestOption{
		Style: mergeStyle,
	}

	if msg := cmd.String("commit-message"); msg != "" {
		opts.Message = msg
	}

	_, err = forgejoSvc.MergePullRequest(owner, repo, index, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Delete branch if requested
	if cmd.Bool("delete-branch") && pr.Head != nil && pr.Head.Ref != "" {
		if err := forgejoSvc.DeleteBranch(owner, repo, pr.Head.Ref); err != nil {
			outputSvc.Print(fmt.Sprintf("Warning: Failed to delete branch '%s': %v", pr.Head.Ref, err))
		} else {
			outputSvc.Print(fmt.Sprintf("Deleted branch: %s", pr.Head.Ref))
		}
	}

	outputSvc.PrintSuccess(fmt.Sprintf("Merged PR #%d", index))
	return nil
}
