package branch

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CreateCmd returns the branch create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Create,
		Usage:     "Create a new branch",
		ArgsUsage: "<branch-name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:  "ref",
				Usage: "Source branch or commit SHA",
				Value: "main",
			},
		},
		Action: createAction,
	}
}

func createAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("branch name is required", 1)
	}

	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	branchName := cmd.Args().First()
	ref := cmd.String("ref")

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	return performCreateBranch(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, branchName, ref)
}

// performCreateBranch creates a new branch in a repository.
func performCreateBranch(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, branchName, ref string) error {
	opts := forgejo_sdk.CreateBranchOption{
		BranchName:    branchName,
		OldBranchName: ref,
	}

	branch, err := forgejoSvc.CreateBranch(owner, repo, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(branch)
}
