package pr

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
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
			&cli.BoolFlag{
				Name:  "commits",
				Usage: "Show commits",
			},
			&cli.BoolFlag{
				Name:  "files",
				Usage: "Show changed files",
			},
			&cli.BoolFlag{
				Name:  "comments",
				Usage: "Show comments",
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

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	pr, err := forgejoSvc.GetPullRequest(owner, repo, index)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(pr)
	}

	// Text output - minimal format
	status := constants.StateOpen
	if string(pr.State) == constants.StateClosed {
		status = constants.StateClosed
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

	// Show commits if requested
	if cmd.Bool("commits") {
		commits, err := forgejoSvc.ListPRCommits(owner, repo, index, forgejo_sdk.ListPullRequestCommitsOptions{})
		if err == nil && len(commits) > 0 {
			outputSvc.Print("")
			outputSvc.Print("--- Commits ---")
			for _, c := range commits {
				sha := c.SHA
				if len(sha) > 7 {
					sha = sha[:7]
				}
				message := ""
				if c.Commit != nil {
					message = c.Commit.Message
				}
				outputSvc.Print(fmt.Sprintf("%s %s", sha, message))
			}
		}
	}

	// Show files if requested
	if cmd.Bool("files") {
		files, err := forgejoSvc.ListPRFiles(owner, repo, index, forgejo_sdk.ListPullRequestFilesOptions{})
		if err == nil && len(files) > 0 {
			outputSvc.Print("")
			outputSvc.Print("--- Changed Files ---")
			for _, f := range files {
				status := "M"
				if f.Additions > 0 && f.Deletions == 0 {
					status = "A"
				} else if f.Deletions > 0 && f.Additions == 0 {
					status = "D"
				}
				outputSvc.Print(fmt.Sprintf("%s %s (+%d/-%d)", status, f.Filename, f.Additions, f.Deletions))
			}
		}
	}

	// Show comments if requested
	if cmd.Bool("comments") {
		comments, err := forgejoSvc.ListIssueComments(owner, repo, index, forgejo_sdk.ListIssueCommentOptions{})
		if err == nil && len(comments) > 0 {
			outputSvc.Print("")
			outputSvc.Print("--- Comments ---")
			for _, c := range comments {
				outputSvc.Print(fmt.Sprintf("%s: %s", c.User.UserName, c.Body))
			}
		}
	}

	return nil
}
