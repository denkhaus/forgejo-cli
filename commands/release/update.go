package release

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// UpdateCmd returns the release update command.
func UpdateCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Update,
		Aliases:   []string{"edit"},
		Usage:     "Update a release by its ID or tag",
		ArgsUsage: "<release-id-or-tag>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "tag", Usage: "New tag name"},
			&cli.StringFlag{Name: "title", Usage: "New release title"},
			&cli.StringFlag{Name: "note", Aliases: []string{output.FieldBody}, Usage: "New release notes"},
			&cli.StringFlag{Name: NoteFile, Usage: "Read new release notes from a file (use \"-\" for stdin)"},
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

	// TagName/Title/Target are plain strings WITHOUT omitempty in forgejo-sdk
	// (v2.5.0), so setting them unconditionally would serialize "" and clobber
	// the existing values — the same bug class as #138. Gate every PATCH field
	// behind IsSet. Note is *string + omitempty: nil omits "body" (notes
	// preserved); OptionalString("") clears deliberately.
	opts := forgejo_sdk.EditReleaseOption{}
	if cmd.IsSet(Tag) {
		opts.TagName = cmd.String(Tag)
	}
	if cmd.IsSet(output.FieldTitle) {
		opts.Title = cmd.String(output.FieldTitle)
	}
	if cmd.IsSet(output.FieldTarget) {
		opts.Target = cmd.String(output.FieldTarget)
	}
	// Resolve note content only when a note flag is set, matching the issue
	// update guard (commands/issue/update.go). When neither is set, Note stays
	// nil → existing notes are preserved via omitempty (forgejo-cli #138).
	noteSet := cmd.IsSet(Note) || cmd.IsSet(NoteFile)
	var note string
	if noteSet {
		n, err := shared.ResolveContent(cmd, Note, NoteFile)
		if err != nil {
			return cli.Exit(err.Error(), 1)
		}
		note = n
	}
	opts.Note = noteOption(noteSet, note)
	// Only send draft/prerelease when explicitly set (partial PATCH update).
	if cmd.IsSet(output.FieldDraft) {
		v := cmd.Bool(output.FieldDraft)
		opts.IsDraft = &v
	}
	if cmd.IsSet(output.FieldPrerelease) {
		v := cmd.Bool(output.FieldPrerelease)
		opts.IsPrerelease = &v
	}

	return performUpdateRelease(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, id, opts)
}

// performUpdateRelease updates a release by ID.
func performUpdateRelease(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, id int64, opts forgejo_sdk.EditReleaseOption) error {
	r, err := forgejoSvc.UpdateRelease(owner, repo, id, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Updated release %d (%s)", r.ID, r.TagName))
}

// performUpdateReleaseByTag resolves a tag to ID and updates the release.
func performUpdateReleaseByTag(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, tag string, opts forgejo_sdk.EditReleaseOption) error {
	r, err := forgejoSvc.GetReleaseByTag(owner, repo, tag)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return performUpdateRelease(outputSvc, forgejoSvc, owner, repo, r.ID, opts)
}

// noteOption returns the *string for EditReleaseOption.Note. When no note flag
// was set (noteSet=false), it returns nil so the field is omitted via omitempty
// and the existing release notes are preserved; otherwise it wraps the resolved
// note — including "" for a wire-level clear. NOTE: Forgejo v16 treats body=""
// as a no-op (the server ignores an empty body), so --note "" does NOT actually
// clear notes on v16; see TestReleaseUpdatePreservesUnsetFields (integration).
// The wire contract (OptionalString("") -> body="") is guarded by TestNoteOption.
// See forgejo-cli #138.
func noteOption(noteSet bool, note string) *string {
	if !noteSet {
		return nil
	}
	return forgejo_sdk.OptionalString(note)
}
