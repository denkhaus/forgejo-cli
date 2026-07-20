package repo

import (
	"context"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// NotesCmd returns the repo notes command group.
func NotesCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Notes,
		Usage: "Manage git notes on commits",
		Commands: []*cli.Command{
			notesAddCmd(),
			notesGetCmd(),
		},
	}
}

func notesAddCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Add,
		Usage:     "Add or replace a git note on a commit",
		ArgsUsage: "<commit-sha>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "message", Usage: "Note message", Required: true},
		},
		Action: notesAddAction,
	}
}

func notesGetCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Get,
		Aliases:   []string{"show"},
		Usage:     "Get the git note for a commit",
		ArgsUsage: "<commit-sha>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    notesGetAction,
	}
}

func notesAddAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("commit SHA is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	commitSha := cmd.Args().First()
	message := cmd.String("message")

	return performAddNote(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, commitSha, message)
}

// performAddNote adds or replaces a git note on a commit.
func performAddNote(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, commitSha, message string) error {
	note, err := forgejoSvc.SetNote(owner, repo, commitSha, models.NoteOptions{
		Message: message,
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(note)
}

func notesGetAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("commit SHA is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	commitSha := cmd.Args().First()

	return performGetNote(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, commitSha)
}

// performGetNote gets a git note for a commit.
func performGetNote(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, commitSha string) error {
	note, err := forgejoSvc.GetNote(owner, repo, commitSha)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(note)
}
