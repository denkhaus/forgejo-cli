package release

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// CreateCmd returns the release create command.
func CreateCmd() *cli.Command {
	return &cli.Command{
		Name:  "create",
		Usage: "Create a release",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "tag", Usage: "Tag name", Required: true},
			&cli.StringFlag{Name: "title", Usage: "Release title"},
			&cli.StringFlag{Name: "note", Aliases: []string{"body"}, Usage: "Release notes"},
			&cli.StringFlag{Name: "target", Usage: "Target branch or commit"},
			&cli.BoolFlag{Name: "draft", Usage: "Create as draft"},
			&cli.BoolFlag{Name: "prerelease", Usage: "Mark as prerelease"},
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

	opts := forgejo_sdk.CreateReleaseOption{
		TagName:      cmd.String("tag"),
		Title:        cmd.String("title"),
		Note:         cmd.String("note"),
		Target:       cmd.String("target"),
		IsDraft:      cmd.Bool("draft"),
		IsPrerelease: cmd.Bool("prerelease"),
	}

	return performCreateRelease(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, opts)
}

// performCreateRelease creates a release on the given repository.
func performCreateRelease(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, opts forgejo_sdk.CreateReleaseOption) error {
	r, err := forgejoSvc.CreateRelease(owner, repo, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(r)
}
