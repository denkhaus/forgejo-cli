package issue

import (
	"context"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// AssigneesListCmd returns the issue assignees list command, which lists the
// users that can be assigned to issues in a repository.
func AssigneesListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
		Aliases: []string{"ls"},
		Usage:   "List users available for issue assignment in a repository",
		Flags: []cli.Flag{
			shared.RepoFlag,
		},
		Action: assigneesListAction,
	}
}

func assigneesListAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	users, err := forgejoSvc.GetAssignees(cmdCtx.Owner, cmdCtx.Repo)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(users)
}
