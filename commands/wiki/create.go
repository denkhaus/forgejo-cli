package wiki

import (
	"context"
	"encoding/base64"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CreateCmd returns the wiki create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Create,
		Usage: "Create a wiki page",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "title", Usage: "Page title", Required: true},
			&cli.StringFlag{Name: "content", Usage: "Page content (plain text; base64-encoded for the API)"},
			&cli.StringFlag{Name: "content-file", Usage: "Read page content from a file (use \"-\" for stdin)"},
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

	content, err := shared.ResolveContent(cmd, "content", "content-file")
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if err := doCreateWikiPage(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.String("title"), content, cmd.String("message")); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doCreateWikiPage creates a wiki page. Extracted for testing.
func doCreateWikiPage(out output.OutputService, svc shared.ForgejoService, owner, repo, title, content, message string) error {
	page, err := svc.CreateWikiPage(owner, repo, models.CreateWikiPageOptions{
		Title:         title,
		ContentBase64: base64.StdEncoding.EncodeToString([]byte(content)),
		Message:       message,
	})
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(page)
}
