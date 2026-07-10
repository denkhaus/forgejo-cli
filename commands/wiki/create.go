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

// CreateCmd returns the wiki create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:  "create",
		Usage: "Create a wiki page",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "title", Usage: "Page title", Required: true},
			&cli.StringFlag{Name: "content", Usage: "Page content (plain text; base64-encoded for the API)"},
			&cli.StringFlag{Name: "message", Usage: "Commit message"},
		},
		Action: createAction,
	}
}

func createAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	page, err := forgejoSvc.CreateWikiPage(cmdCtx.Owner, cmdCtx.Repo, models.CreateWikiPageOptions{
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
