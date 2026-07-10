package pr

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ReviewCmd returns the pr review command group.
func ReviewCmd() *cli.Command {
	return &cli.Command{
		Name:  "review",
		Usage: "Manage pull request reviews",
		Commands: []*cli.Command{
			reviewListCmd(),
			reviewCreateCmd(),
			reviewRequestCmd(),
			reviewDismissCmd(),
			reviewUnDismissCmd(),
		},
	}
}

func reviewListCmd() *cli.Command {
	return &cli.Command{
		Name:      "list",
		Aliases:   []string{"ls"},
		Usage:     "List reviews on a pull request",
		ArgsUsage: "<pr-number>",
		Flags:     prListFlags(),
		Action:    reviewListAction,
	}
}

func reviewCreateCmd() *cli.Command {
	return &cli.Command{
		Name:      "create",
		Usage:     "Create a review (pending until submitted)",
		ArgsUsage: "<pr-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "event", Usage: "approve, request-changes, or comment", Value: "comment"},
			&cli.StringFlag{Name: "body", Usage: "Review body"},
		},
		Action: reviewCreateAction,
	}
}

func reviewRequestCmd() *cli.Command {
	return &cli.Command{
		Name:      "request",
		Usage:     "Request reviewers (use --remove to unrequest)",
		ArgsUsage: "<pr-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "reviewers", Usage: "Comma-separated reviewer usernames"},
			&cli.BoolFlag{Name: "remove", Usage: "Remove the requested reviewers"},
		},
		Action: reviewRequestAction,
	}
}

func reviewDismissCmd() *cli.Command {
	return &cli.Command{
		Name:      "dismiss",
		Usage:     "Dismiss a review",
		ArgsUsage: "<pr-number> <review-id>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "message", Usage: "Dismissal reason"},
		},
		Action: reviewDismissAction,
	}
}

func reviewUnDismissCmd() *cli.Command {
	return &cli.Command{
		Name:      "undismiss",
		Usage:     "Un-dismiss a review",
		ArgsUsage: "<pr-number> <review-id>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    reviewUnDismissAction,
	}
}

func reviewListAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	applyOutput(cmd, outputSvc)

	reviews, err := forgejoSvc.ListPRReviews(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, forgejo_sdk.ListPullReviewsOptions{
		ListOptions: pageListOptions(cmd),
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(reviews)
}

func reviewCreateAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	state, err := parseReviewState(cmd.String("event"))
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	review, err := forgejoSvc.CreatePullReview(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, forgejo_sdk.CreatePullReviewOptions{
		State: state,
		Body:  cmd.String("body"),
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(review)
}

func reviewRequestAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := models.PullReviewRequestOptions{
		Reviewers: shared.ParseIDList(cmd.String("reviewers")),
	}

	if cmd.Bool("remove") {
		if err := forgejoSvc.DeleteReviewRequests(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, opts); err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
		return outputSvc.PrintSuccess(fmt.Sprintf("Removed review requests from PR #%d", cmdCtx.Index))
	}

	if err := forgejoSvc.CreateReviewRequests(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, opts); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Requested reviewers on PR #%d", cmdCtx.Index))
}

func reviewDismissAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, reviewID, err := parseReviewIDArg(cmd)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := forgejoSvc.DismissPullReview(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, reviewID, models.DismissPullReviewOptions{
		Message: cmd.String("message"),
	}); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Dismissed review %d on PR #%d", reviewID, cmdCtx.Index))
}

func reviewUnDismissAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, reviewID, err := parseReviewIDArg(cmd)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := forgejoSvc.UnDismissPullReview(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, reviewID); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Un-dismissed review %d on PR #%d", reviewID, cmdCtx.Index))
}

// parseReviewIDArg parses repo context + issue index + a second positional review ID.
func parseReviewIDArg(cmd *cli.Command) (*shared.CommandContext, int64, error) {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return nil, 0, err
	}
	if cmd.NArg() < 2 {
		return nil, 0, fmt.Errorf("review ID is required")
	}
	reviewID, perr := shared.ParseIndex(cmd.Args().Get(1))
	if perr != nil {
		return nil, 0, fmt.Errorf("invalid review ID: %w", perr)
	}
	return cmdCtx, reviewID, nil
}

// parseReviewState maps a friendly event name to the SDK review state.
func parseReviewState(event string) (forgejo_sdk.ReviewStateType, error) {
	switch event {
	case "approve", "approved", "APPROVED":
		return forgejo_sdk.ReviewStateApproved, nil
	case "request-changes", "request_changes", "REQUEST_CHANGES":
		return forgejo_sdk.ReviewStateRequestChanges, nil
	case "comment", "COMMENT":
		return forgejo_sdk.ReviewStateComment, nil
	default:
		return "", fmt.Errorf("unknown review event %q (use approve, request-changes, or comment)", event)
	}
}
