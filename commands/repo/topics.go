package repo

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// TopicsCmd returns the repo topics command group.
func TopicsCmd() *cli.Command {
	return &cli.Command{
		Name:    "topics",
		Aliases: []string{"topic"},
		Usage:   "Manage repository topics",
		Commands: []*cli.Command{
			topicsListCmd(),
			topicsAddCmd(),
			topicsRemoveCmd(),
			topicsSetCmd(),
		},
	}
}

func topicsListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Aliases: []string{"ls"},
		Usage:   "List repository topics",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
		},
		Action: topicsListAction,
	}
}

func topicsAddCmd() *cli.Command {
	return &cli.Command{
		Name:      "add",
		Usage:     "Add a topic",
		ArgsUsage: "<topic>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    topicsAddAction,
	}
}

func topicsRemoveCmd() *cli.Command {
	return &cli.Command{
		Name:      "remove",
		Aliases:   []string{"rm"},
		Usage:     "Remove a topic",
		ArgsUsage: "<topic>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    topicsRemoveAction,
	}
}

func topicsSetCmd() *cli.Command {
	return &cli.Command{
		Name:  "set",
		Usage: "Replace all topics",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "topics", Usage: "Comma-separated topic list"},
		},
		Action: topicsSetAction,
	}
}

func topicsListAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	applyRepoOutput(cmd, outputSvc)

	topics, err := forgejoSvc.ListRepoTopics(cmdCtx.Owner, cmdCtx.Repo, forgejo_sdk.ListRepoTopicsOptions{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(map[string]any{"topics": topics})
}

func topicsAddAction(ctx context.Context, cmd *cli.Command) error {
	return applyTopicMutation(ctx, cmd, func(svc shared.ForgejoService, owner, repo, topic string) error {
		return svc.AddRepoTopic(owner, repo, topic)
	}, "Added topic %s")
}

func topicsRemoveAction(ctx context.Context, cmd *cli.Command) error {
	return applyTopicMutation(ctx, cmd, func(svc shared.ForgejoService, owner, repo, topic string) error {
		return svc.DeleteRepoTopic(owner, repo, topic)
	}, "Removed topic %s")
}

func applyTopicMutation(ctx context.Context, cmd *cli.Command, op func(shared.ForgejoService, string, string, string) error, success string) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if cmd.NArg() == 0 {
		return cli.Exit("topic is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	topic := cmd.Args().First()

	if err := op(forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, topic); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf(success, topic))
}

func topicsSetAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	topics := shared.ParseIDList(cmd.String("topics"))
	if err := forgejoSvc.SetRepoTopics(cmdCtx.Owner, cmdCtx.Repo, topics); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(map[string]any{"topics": topics})
}
