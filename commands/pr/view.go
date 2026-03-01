package pr

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/forgejo"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/urfave/cli/v3"
)

// ViewCmd returns the pr view command.
func ViewCmd() *cli.Command {
	return &cli.Command{
		Name:      "view",
		Usage:     "View a pull request",
		Aliases:   []string{"v"},
		ArgsUsage: "<pr-number>",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "repo",
				Usage:   "Repository in owner/repo format",
				Sources: cli.EnvVars("FORGEJO_REPO"),
			},
		},
		Action: viewAction,
	}
}

func viewAction(ctx context.Context, cmd *cli.Command) error {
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

	pr, err := forgejoSvc.GetPullRequest(owner, repo, index)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(pr)
	}

	// Text output - minimal format
	status := "open"
	if pr.State == "closed" {
		status = "closed"
		if pr.HasMerged {
			status = "merged"
		}
	}
	outputSvc.Print(fmt.Sprintf("PR #%d: %s", pr.Index, pr.Title))
	outputSvc.Print(fmt.Sprintf("Status: %s | Author: %s", status, pr.User.UserName))
	outputSvc.Print(fmt.Sprintf("Branch: %s -> %s", pr.Head.Ref, pr.Base.Ref))
	if pr.Body != "" {
		outputSvc.Print("")
		outputSvc.Print(pr.Body)
	}

	return nil
}
