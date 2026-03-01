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

// CloseCmd returns the pr close command.
func CloseCmd() *cli.Command {
	return &cli.Command{
		Name:      "close",
		Usage:     "Close a pull request",
		ArgsUsage: "<pr-number>",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "repo",
				Usage:   "Repository in owner/repo format",
				Sources: cli.EnvVars("FORGEJO_REPO"),
			},
		},
		Action: closeAction,
	}
}

func closeAction(ctx context.Context, cmd *cli.Command) error {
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

	// Close the PR
	state := forgejo_sdk.StateClosed
	opts := forgejo_sdk.EditPullRequestOption{
		State: &state,
	}

	pr, err := forgejoSvc.UpdatePullRequest(owner, repo, index, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(pr)
	}

	outputSvc.PrintSuccess(fmt.Sprintf("Closed PR #%d", pr.Index))
	return nil
}
