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

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService]()
	outputSvc := di.MustInvoke[output.OutputService]()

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

	outputSvc.PrintSuccess(fmt.Sprintf("Merged PR #%d", index))
	return nil
}
