package repo

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CreateCmd returns the repo create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Create,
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
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	name := cmd.String(output.FieldName)
	description := cmd.String(output.FieldDescription)
	private := cmd.Bool("private")

	return performCreateRepo(outputSvc, forgejoSvc, name, description, private)
}

// performCreateRepo creates a new repository.
func performCreateRepo(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, name, description string, private bool) error {
	opts := forgejo_sdk.CreateRepoOption{
		Name:        name,
		Description: description,
		Private:     private,
	}

	repo, err := forgejoSvc.CreateRepo(opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(repo)
}
