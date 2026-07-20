package repo

import (
	"context"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ViewCmd returns the repo view command.
func ViewCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.View,
		Usage:     "View repository information",
		Aliases:   []string{"v"},
		ArgsUsage: "[owner/repo]",
		Flags: []cli.Flag{
			shared.RepoFlag,
		},
		Action: viewAction,
	}
}

func viewAction(ctx context.Context, cmd *cli.Command) error {
	repoRef := cmd.String("repo")
	if cmd.NArg() > 0 {
		repoRef = cmd.Args().First()
	}
	if repoRef == "" {
		return cli.Exit("repository is required (use --repo or FORGEJO_REPO)", 1)
	}

	owner, repo, err := shared.ParseRepoRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performViewRepo(outputSvc, forgejoSvc, owner, repo)
}

// performViewRepo fetches and prints a single repository.
func performViewRepo(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string) error {
	repository, err := forgejoSvc.GetRepo(owner, repo)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(repository)
}
