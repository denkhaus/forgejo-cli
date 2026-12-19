package pr

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	forgejo_sdk "github.com/denkhaus/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
	"github.com/urfave/cli/v3"
)

// MergeCmd returns the pr merge command.
func MergeCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Merge,
		Usage:     "Merge a pull request",
		ArgsUsage: "<pr-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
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
			&cli.StringFlag{
				Name:  "comment-file",
				Usage: "Read the merge comment from a file (use \"-\" for stdin)",
			},
			&cli.BoolFlag{
				Name:  "force",
				Usage: "Bypass safety checks (state, mergeable)",
			},
		},
		Action: mergeAction,
	}
}

func mergeAction(ctx context.Context, cmd *cli.Command) error {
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
	squash := cmd.Bool("squash")
	rebase := cmd.Bool("rebase")
	commitMessage := cmd.String("commit-message")
	deleteBranch := cmd.Bool("delete-branch")
	force := cmd.Bool("force")

	return doMerge(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, comment, squash, rebase, commitMessage, deleteBranch, force)
}

// doMerge merges a pull request with the specified options.
func doMerge(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, comment string, squash, rebase bool, commitMessage string, deleteBranch, force bool) error {
	// Get PR info first (for branch name if deleting)
	pr, err := forgejoSvc.GetPullRequest(owner, repo, index)
	if err != nil {
		_ = outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Safety checks (unless --force is specified)
	if !force {
		if err := validatePRForMerge(pr, outputSvc); err != nil {
			return err
		}
	}

	// Add comment if provided
	if comment != "" {
		_, err := forgejoSvc.CreateIssueComment(owner, repo, index, forgejo_sdk.CreateIssueCommentOption{
			Body: comment,
		})
		if err != nil {
			shared.LogIgnoredError("Failed to add comment to PR #%d: %v", index, err)
			_ = outputSvc.Print(fmt.Sprintf("Warning: Failed to add comment: %v", err))
		}
	}

	// Determine merge style
	mergeStyle := forgejo_sdk.MergeStyleMerge
	if squash {
		mergeStyle = forgejo_sdk.MergeStyleSquash
	} else if rebase {
		mergeStyle = forgejo_sdk.MergeStyleRebase
	}

	opts := forgejo_sdk.MergePullRequestOption{
		Style: mergeStyle,
	}

	if commitMessage != "" {
		opts.Message = commitMessage
	}

	merged, err := forgejoSvc.MergePullRequest(owner, repo, index, opts)
	if err != nil {
		_ = outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// The SDK reports the server verdict via merged (HTTP 200 vs any
	// other status) and leaves err nil for rejections such as unmet
	// branch protection. A false verdict means nothing was merged —
	// fail loudly and skip side effects like branch deletion.
	if !merged {
		rejected := fmt.Errorf("the server did not merge PR #%d — check branch protection rules (approvals, status checks) and that the PR is still open", index)
		_ = outputSvc.PrintError(rejected)
		return cli.Exit("", 1)
	}

	// Delete branch if requested
	if deleteBranch && pr.Head != nil && pr.Head.Ref != "" {
		if err := forgejoSvc.DeleteBranch(owner, repo, pr.Head.Ref); err != nil {
			_ = outputSvc.Print(fmt.Sprintf("Warning: Failed to delete branch '%s': %v", pr.Head.Ref, err))
		} else {
			_ = outputSvc.Print(fmt.Sprintf("Deleted branch: %s", pr.Head.Ref))
		}
	}

	_ = outputSvc.PrintSuccess(fmt.Sprintf("Merged PR #%d", index))
	return nil
}

// validatePRForMerge performs safety checks before merging a PR.
func validatePRForMerge(pr *models.PullRequest, outputSvc output.OutputService) error {
	var errors []string

	// Check if PR state is open
	if string(pr.State) != constants.StateOpen {
		errors = append(errors, fmt.Sprintf("PR #%d is not open (current state: %s)", pr.Index, pr.State))
	}

	// Check if PR is already merged
	if pr.HasMerged {
		errors = append(errors, fmt.Sprintf("PR #%d has already been merged", pr.Index))
	}

	// Check if PR is mergeable
	if !pr.Mergeable {
		_ = outputSvc.Print(fmt.Sprintf("Warning: PR #%d has merge conflicts and cannot be merged", pr.Index))
		_ = outputSvc.Print("Hint: Resolve conflicts in the PR before merging")
		errors = append(errors, "PR has merge conflicts")
	}

	if len(errors) > 0 {
		_ = outputSvc.PrintError(fmt.Errorf("merge blocked: %v", errors))
		return cli.Exit("", 1)
	}

	return nil
}
