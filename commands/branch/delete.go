package branch

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/forgejo"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/urfave/cli/v3"
)

// DeleteCmd returns the branch delete command.
func DeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      "delete",
		Usage:     "Delete a branch",
		Aliases:   []string{"del", "rm"},
		ArgsUsage: "<branch-name>",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "repo",
				Usage:   "Repository in owner/repo format",
				Sources: cli.EnvVars("FORGEJO_REPO"),
			},
		},
		Action: deleteAction,
	}
}

func deleteAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("branch name is required", 1)
	}

	repoRef := cmd.String("repo")
	if repoRef == "" {
		return cli.Exit("repository is required (use --repo or FORGEJO_REPO)", 1)
	}

	owner, repo, err := parseRepoRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	branchName := cmd.Args().First()

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	err = forgejoSvc.DeleteBranch(owner, repo, branchName)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	outputSvc.PrintSuccess(fmt.Sprintf("Deleted branch: %s", branchName))
	return nil
}
