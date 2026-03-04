package branch

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ListCmd returns the branch list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Usage:   "List branches in a repository",
		Aliases: []string{"ls"},
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.IntFlag{
				Name:  "limit",
				Usage: "Maximum number of branches to list",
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

	owner, repo, err := shared.ParseRepoRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	limit := cmd.Int("limit")

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := forgejo_sdk.ListRepoBranchesOptions{
		ListOptions: forgejo_sdk.ListOptions{
			PageSize: limit,
		},
	}

	branches, err := forgejoSvc.ListBranches(owner, repo, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(branches)
}
