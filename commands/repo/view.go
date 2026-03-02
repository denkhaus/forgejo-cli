package repo

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/forgejo"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/urfave/cli/v3"
)

// ViewCmd returns the repo view command.
func ViewCmd() *cli.Command {
	return &cli.Command{
		Name:      "view",
		Usage:     "View repository information",
		Aliases:   []string{"v"},
		ArgsUsage: "[owner/repo]",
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
	repoRef := cmd.String("repo")
	if cmd.NArg() > 0 {
		repoRef = cmd.Args().First()
	}
	if repoRef == "" {
		return cli.Exit("repository is required (use --repo or FORGEJO_REPO)", 1)
	}

	owner, repo, err := ParseRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	repository, err := forgejoSvc.GetRepo(owner, repo)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(repository)
	}

	// Text output - minimal format
	outputSvc.Print(fmt.Sprintf("%s/%s", owner, repo))
	outputSvc.Print(fmt.Sprintf("Description: %s", repository.Description))
	outputSvc.Print(fmt.Sprintf("Stars: %d | Forks: %d | Issues: %d", repository.Stars, repository.Forks, repository.OpenIssues))
	outputSvc.Print(fmt.Sprintf("URL: %s", repository.HTMLURL))

	return nil
}
