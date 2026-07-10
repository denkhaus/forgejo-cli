package repo

import (
	"context"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// NotesCmd returns the repo notes command group.
func NotesCmd() *cli.Command {
	return &cli.Command{
		Name:  "notes",
		Usage: "Manage git notes on commits",
		Commands: []*cli.Command{
			notesAddCmd(),
			notesGetCmd(),
		},
	}
}

func notesAddCmd() *cli.Command {
	return &cli.Command{
		Name:      "add",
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
		Name:      "get",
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

	note, err := forgejoSvc.SetNote(cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First(), models.NoteOptions{
		Message: cmd.String("message"),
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

	note, err := forgejoSvc.GetNote(cmdCtx.Owner, cmdCtx.Repo, cmd.Args().First())
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(note)
}
