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

// ListCmd returns the pr list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Usage:   "List pull requests in a repository",
		Aliases: []string{"ls"},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "repo",
				Usage:   "Repository in owner/repo format",
				Sources: cli.EnvVars("FORGEJO_REPO"),
			},
			&cli.StringFlag{
				Name:  "state",
				Usage: "Filter by state (open, closed, all)",
				Value: "open",
			},
			&cli.IntFlag{
				Name:  "limit",
				Usage: "Maximum number of PRs to list",
				Value: 20,
			},
		},
		Action: listAction,
	}
}

func listAction(ctx context.Context, cmd *cli.Command) error {
	repoRef := cmd.String("repo")
	if repoRef == "" {
		return cli.Exit("repository is required (use --repo or FORGEJO_REPO)", 1)
	}

	owner, repo, err := parseRepoRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	state := forgejo_sdk.StateType(cmd.String("state"))
	limit := cmd.Int("limit")

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := forgejo_sdk.ListPullRequestsOptions{
		ListOptions: forgejo_sdk.ListOptions{
			PageSize: limit,
		},
		State: state,
	}

	prs, err := forgejoSvc.ListPullRequests(owner, repo, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(prs)
	}

	// Text output - minimal format
	for _, pr := range prs {
		status := "open"
		if string(pr.State) == "closed" {
			status = "closed"
		}
		outputSvc.Print(fmt.Sprintf("#%d\t%s\t[%s]\t%s -> %s", pr.Index, pr.Title, status, pr.Head.Ref, pr.Base.Ref))
	}

	return nil
}
