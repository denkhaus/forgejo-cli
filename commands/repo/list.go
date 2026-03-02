package repo

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/forgejo"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/urfave/cli/v3"
)

// ListCmd returns the repo list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Usage:   "List your repositories",
		Aliases: []string{"ls"},
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:  "limit",
				Usage: "Maximum number of repos to list",
				Value: 20,
			},
		},
		Action: listAction,
	}
}

func listAction(ctx context.Context, cmd *cli.Command) error {
	limit := cmd.Int("limit")

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := forgejo_sdk.ListReposOptions{
		ListOptions: forgejo_sdk.ListOptions{
			PageSize: limit,
		},
	}

	repos, err := forgejoSvc.ListRepos(opts)
	if err != nil {
		if printErr := outputSvc.PrintError(err); printErr != nil {
			return cli.Exit(printErr.Error(), 1)
		}
		return cli.Exit("", 1)
	}

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(repos)
	}

	// Text output - minimal format
	for _, r := range repos {
		if printErr := outputSvc.Print(fmt.Sprintf("%s\t%s", r.FullName, r.Description)); printErr != nil {
			return printErr
		}
	}

	return nil
}
