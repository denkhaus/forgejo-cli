package pr

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// UpdateCmd returns the pr update command.
func UpdateCmd() *cli.Command {
	return &cli.Command{
		Name:      "update",
		Aliases:   []string{"edit"},
		Usage:     "Update a pull request",
		ArgsUsage: "<pr-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:  "title",
				Usage: "New title",
			},
			&cli.StringFlag{
				Name:  "body",
				Usage: "New description body",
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

	opts := forgejo_sdk.EditPullRequestOption{}
	changed := false
	if cmd.IsSet("title") {
		opts.Title = cmd.String("title")
		changed = true
	}
	if cmd.IsSet("body") {
		opts.Body = cmd.String("body")
		changed = true
	}
	if cmd.IsSet("state") {
		state := forgejo_sdk.StateType(cmd.String("state"))
		opts.State = &state
		changed = true
	}

	if !changed {
		return cli.Exit("no changes specified (use --title, --body, or --state)", 1)
	}

	pr, err := forgejoSvc.UpdatePullRequest(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, opts)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(pr)
}
