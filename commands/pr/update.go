package pr

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// UpdateCmd returns the pr update command.
func UpdateCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Update,
		Aliases:   []string{"edit"},
		Usage:     "Update a pull request",
		ArgsUsage: "<pr-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:  "title",
				Usage: NewTitle,
			},
			&cli.StringFlag{
				Name:  "body",
				Usage: "New description body",
			},
			&cli.StringFlag{
				Name:  "body-file",
				Usage: "Read new description body from a file (use \"-\" for stdin)",
			},
			&cli.StringFlag{
				Name:  "state",
				Usage: "New state (open or closed)",
			},
		},
		Action: updateAction,
	}
}

func updateAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	var title, body, state *string
	if cmd.IsSet("title") {
		t := cmd.String("title")
		title = &t
	}
	if cmd.IsSet("body") || cmd.IsSet("body-file") {
		b, err := shared.ResolveContent(cmd, "body", "body-file")
		if err != nil {
			return cli.Exit(err.Error(), 1)
		}
		body = &b
	}
	if cmd.IsSet("state") {
		s := cmd.String("state")
		state = &s
	}

	return doUpdate(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, title, body, state)
}

// doUpdate updates a pull request with the provided fields.
func doUpdate(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64, title, body, state *string) error {
	opts := forgejo_sdk.EditPullRequestOption{}
	changed := false
	if title != nil {
		opts.Title = *title
		changed = true
	}
	if body != nil {
		opts.Body = *body
		changed = true
	}
	if state != nil {
		stateType := forgejo_sdk.StateType(*state)
		opts.State = &stateType
		changed = true
	}

	if !changed {
		return cli.Exit("no changes specified (use --title, --body, or --state)", 1)
	}

	pr, err := forgejoSvc.UpdatePullRequest(owner, repo, index, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(pr)
}
