package wiki

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ListCmd returns the wiki list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Aliases: []string{"ls"},
		Usage:   "List wiki pages in a repository",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.LimitFlag(10),
			shared.PageFlag(),
		},
		Action: listAction,
	}
}

func listAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	pages, err := forgejoSvc.ListWikiPages(cmdCtx.Owner, cmdCtx.Repo, forgejo_sdk.ListWikiPagesOption{
		ListOptions: forgejo_sdk.ListOptions{
			Page:     cmd.Int("page"),
			PageSize: cmd.Int("limit"),
		},
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(pages)
}
