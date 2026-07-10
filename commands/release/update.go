package release

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// UpdateCmd returns the release update command.
func UpdateCmd() *cli.Command {
	return &cli.Command{
		Name:      "update",
		Aliases:   []string{"edit"},
		Usage:     "Update a release by its ID or tag",
		ArgsUsage: "<release-id-or-tag>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "tag", Usage: "New tag name"},
			&cli.StringFlag{Name: "title", Usage: "New release title"},
			&cli.StringFlag{Name: "note", Aliases: []string{"body"}, Usage: "New release notes"},
			&cli.StringFlag{Name: "target", Usage: "New target branch or commit"},
			&cli.BoolFlag{Name: "draft", Usage: "Mark as draft"},
			&cli.BoolFlag{Name: "prerelease", Usage: "Mark as prerelease"},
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
		return cli.Exit("release ID or tag is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	// EditRelease requires a numeric release ID; resolve a tag to its ID first.
	arg := cmd.Args().First()
	id, perr := shared.ParseIndex(arg)
	if perr != nil {
		r, gerr := forgejoSvc.GetReleaseByTag(cmdCtx.Owner, cmdCtx.Repo, arg)
		if gerr != nil {
			outputSvc.PrintError(gerr)
			return cli.Exit("", 1)
		}
		id = r.ID
	}

	opts := forgejo_sdk.EditReleaseOption{
		TagName: cmd.String("tag"),
		Title:   cmd.String("title"),
		Note:    cmd.String("note"),
		Target:  cmd.String("target"),
	}
	// Only send draft/prerelease when explicitly set (partial PATCH update).
	if cmd.IsSet("draft") {
		v := cmd.Bool("draft")
		opts.IsDraft = &v
	}
	if cmd.IsSet("prerelease") {
		v := cmd.Bool("prerelease")
		opts.IsPrerelease = &v
	}

	r, err := forgejoSvc.UpdateRelease(cmdCtx.Owner, cmdCtx.Repo, id, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Updated release %d (%s)", r.ID, r.TagName))
}
