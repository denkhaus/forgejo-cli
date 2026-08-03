package repo

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// DeleteCmd returns the repo delete command.
func DeleteCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Delete,
		Aliases:   []string{"rm"},
		Usage:     "Delete a repository (irreversible)",
		ArgsUsage: "[owner/repo]",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.DryRunFlag,
			shared.YesFlag,
			&cli.BoolFlag{
				Name:  "force",
				Usage: "Skip the interactive confirmation prompt",
			},
		},
		Action: deleteAction,
	}
}

func deleteAction(ctx context.Context, cmd *cli.Command) error {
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

	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if cmd.Bool("dry-run") {
		return outputSvc.Print(map[string]any{
			"action":  "delete",
			"repo":    repoRef,
			"dry_run": true,
		})
	}

	if !cmd.Bool("force") && !cmd.Bool("yes") {
		if err := shared.ConfirmDestructive(fmt.Sprintf("delete repository %s", repoRef)); err != nil {
			return cli.Exit(err.Error(), 1)
		}
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	if err := forgejoSvc.DeleteRepo(owner, repo); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Deleted repository %s", repoRef))
}
