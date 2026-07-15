// Package user provides user-related CLI commands for forgejo-cli.
package user

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// Command returns the user command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:  "user",
		Usage: "User account operations",
		Commands: []*cli.Command{
			heatmapCmd(),
			followingCmd(),
			followCmd(),
			unfollowCmd(),
			ActionsCmd(),
		},
	}
}

func heatmapCmd() *cli.Command {
	return &cli.Command{
		Name:      "heatmap",
		Usage:     "Show a user's activity heatmap",
		ArgsUsage: "<username>",
		Action:    heatmapAction,
	}
}

func followingCmd() *cli.Command {
	return &cli.Command{
		Name:    "following",
		Aliases: []string{"follows"},
		Usage:   "List users you follow",
		Flags: []cli.Flag{
			shared.OutputFlag,
			shared.LimitFlag(10),
		},
		Action: followingAction,
	}
}

func followCmd() *cli.Command {
	return &cli.Command{
		Name:      "follow",
		Usage:     "Follow a user",
		ArgsUsage: "<username>",
		Action:    followAction,
	}
}

func unfollowCmd() *cli.Command {
	return &cli.Command{
		Name:      "unfollow",
		Usage:     "Unfollow a user",
		ArgsUsage: "<username>",
		Action:    unfollowAction,
	}
}

func heatmapAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("username is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	data, err := forgejoSvc.GetUserHeatmap(cmd.Args().First())
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(data)
}

func followingAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	users, err := forgejoSvc.ListMyFollowing(forgejo_sdk.ListFollowingOptions{
		ListOptions: forgejo_sdk.ListOptions{PageSize: cmd.Int("limit")},
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(users)
}

func followAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("username is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := forgejoSvc.FollowUser(cmd.Args().First()); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Followed %s", cmd.Args().First()))
}

func unfollowAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("username is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := forgejoSvc.UnfollowUser(cmd.Args().First()); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Unfollowed %s", cmd.Args().First()))
}
