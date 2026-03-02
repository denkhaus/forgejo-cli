package pr

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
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
			&cli.BoolFlag{
				Name:  "force",
				Usage: "Bypass safety checks (state, mergeable)",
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
		_ = outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Safety checks (unless --force is specified)
	if !cmd.Bool("force") {
		if err := validatePRForMerge(pr, outputSvc); err != nil {
			return err
		}
	}

	// Add comment if provided
	if comment := cmd.String("comment"); comment != "" {
		_, err := forgejoSvc.CreateIssueComment(owner, repo, index, forgejo_sdk.CreateIssueCommentOption{
			Body: comment,
		})
		if err != nil {
			_ = outputSvc.Print(fmt.Sprintf("Warning: Failed to add comment: %v", err))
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
		_ = outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Delete branch if requested
	if cmd.Bool("delete-branch") && pr.Head != nil && pr.Head.Ref != "" {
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
