package wiki

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// ListCmd returns the wiki list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.List,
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

	if err := doListWikiPages(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.Int("page"), cmd.Int("limit")); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListWikiPages lists wiki pages. Extracted for testing.
func doListWikiPages(out output.OutputService, svc shared.ForgejoService, owner, repo string, page, limit int) error {
	pages, err := svc.ListWikiPages(owner, repo, forgejo_sdk.ListWikiPagesOption{
		ListOptions: forgejo_sdk.ListOptions{
			Page:     page,
			PageSize: limit,
		},
	})
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(pages)
}
