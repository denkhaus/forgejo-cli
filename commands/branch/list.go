package branch

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/forgejo"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/urfave/cli/v3"
)

// ListCmd returns the branch list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Usage:   "List branches in a repository",
		Aliases: []string{"ls"},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "repo",
				Usage:   "Repository in owner/repo format",
				Sources: cli.EnvVars("FORGEJO_REPO"),
			},
			&cli.IntFlag{
				Name:  "limit",
				Usage: "Maximum number of branches to list",
				Value: 20,
			},
			&cli.BoolFlag{
				Name:  "protected",
				Usage: "Show only protected branches",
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

	limit := cmd.Int("limit")
	protectedOnly := cmd.Bool("protected")

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := forgejo_sdk.ListRepoBranchesOptions{
		ListOptions: forgejo_sdk.ListOptions{
			PageSize: limit,
		},
	}

	branches, err := forgejoSvc.ListBranches(owner, repo, opts)
	if err != nil {
		if printErr := outputSvc.PrintError(err); printErr != nil {
			return cli.Exit(printErr.Error(), 1)
		}
		return cli.Exit("", 1)
	}

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(branches)
	}

	// Text output - show branch name and commit SHA
	for _, branch := range branches {
		// Filter by protected if requested
		if protectedOnly && !branch.Protected {
			continue
		}

		var output string
		if branch.Commit != nil && branch.Commit.ID != "" {
			output = fmt.Sprintf("%s\t%s", branch.Name, branch.Commit.ID)
		} else {
			output = branch.Name
		}

		if printErr := outputSvc.Print(output); printErr != nil {
			return printErr
		}
	}

	return nil
}
