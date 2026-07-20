package branch

import (
	"context"
	"fmt"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// UnprotectCmd returns the branch unprotect command.
func UnprotectCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Unprotect,
		Usage:     "Remove branch protection rules",
		ArgsUsage: "<branch-name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
		},
		Action: unprotectAction,
	}
}

func unprotectAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("branch name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	branchName := cmd.Args().First()

	return performUnprotectBranch(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, branchName)
}

// performUnprotectBranch removes branch protection rules from a branch.
func performUnprotectBranch(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, branchName string) error {
	if err := forgejoSvc.DeleteBranchProtection(owner, repo, branchName); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Removed protection for branch %s", branchName))
}
