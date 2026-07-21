package repo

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

// TopicsCmd returns the repo topics command group.
func TopicsCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.Topics,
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
		Name:    constants.List,
		Aliases: []string{"ls"},
		Usage:   "List repository topics",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.OutputFlag,
			shared.ColorFlag,
		},
		Action: topicsListAction,
	}
}

func topicsAddCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Add,
		Usage:     "Add a topic",
		ArgsUsage: "<topic>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    topicsAddAction,
	}
}

func topicsRemoveCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Remove,
		Aliases:   []string{"rm"},
		Usage:     "Remove a topic",
		ArgsUsage: "<topic>",
		Flags:     []cli.Flag{shared.RepoFlag},
		Action:    topicsRemoveAction,
	}
}

func topicsSetCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Set,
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
	output.ApplyOutput(cmd, outputSvc)

	return performListTopics(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo)
}

// performListTopics lists topics for a repository.
func performListTopics(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string) error {
	topics, err := forgejoSvc.ListRepoTopics(owner, repo, forgejo_sdk.ListRepoTopicsOptions{})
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

// performAddTopic adds a topic to a repository.
func performAddTopic(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, topic string) error {
	if err := forgejoSvc.AddRepoTopic(owner, repo, topic); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Added topic %s", topic))
}

// performRemoveTopic removes a topic from a repository.
func performRemoveTopic(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo, topic string) error {
	if err := forgejoSvc.DeleteRepoTopic(owner, repo, topic); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.PrintSuccess(fmt.Sprintf("Removed topic %s", topic))
}

func topicsSetAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	topics := shared.ParseIDList(cmd.String("topics"))

	return performSetTopics(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, topics)
}

// performSetTopics sets all topics for a repository (replaces existing).
func performSetTopics(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, topics []string) error {
	if err := forgejoSvc.SetRepoTopics(owner, repo, topics); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(map[string]any{"topics": topics})
}
