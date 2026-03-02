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

// CreateCmd returns the repo create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:  "create",
		Usage: "Create a new repository",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "name",
				Usage:    "Repository name",
				Required: true,
			},
			&cli.StringFlag{
				Name:  "description",
				Usage: "Repository description",
			},
			&cli.BoolFlag{
				Name:  "private",
				Usage: "Make repository private",
			},
		},
		Action: createAction,
	}
}

func createAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[forgejo.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	opts := forgejo_sdk.CreateRepoOption{
		Name:        cmd.String("name"),
		Description: cmd.String("description"),
		Private:     cmd.Bool("private"),
	}

	repo, err := forgejoSvc.CreateRepo(opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	if outputSvc.IsJSONMode() {
		return outputSvc.Print(repo)
	}

	outputSvc.PrintSuccess(fmt.Sprintf("Created repository: %s", repo.FullName))
	return nil
}
