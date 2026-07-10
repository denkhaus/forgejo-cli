package wiki

import (
	"context"
	"encoding/base64"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// UpdateCmd returns the wiki update command.
func UpdateCmd() *cli.Command {
	return &cli.Command{
		Name:      "update",
		Aliases:   []string{"edit"},
		Usage:     "Update a wiki page",
		ArgsUsage: "<page-name>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "title", Usage: "New page title (leave empty to keep unchanged)"},
			&cli.StringFlag{Name: "content", Usage: "New page content (plain text; base64-encoded for the API)"},
			&cli.StringFlag{Name: "message", Usage: "Commit message"},
		},
		Action: updateAction,
	}
}

func updateAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("page name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	page, err := forgejoSvc.UpdateWikiPage(cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First(), models.CreateWikiPageOptions{
		Title:         cmd.String("title"),
		ContentBase64: base64.StdEncoding.EncodeToString([]byte(cmd.String("content"))),
		Message:       cmd.String("message"),
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(page)
}
