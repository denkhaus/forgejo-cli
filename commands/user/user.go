// Package user provides user-related CLI commands for forgejo-cli.
package user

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

// Command returns the user command group.
func Command() *cli.Command {
	return &cli.Command{
		Name:  constants.User,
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
		Name:      constants.Heatmap,
		Usage:     "Show a user's activity heatmap",
		ArgsUsage: "<username>",
		Action:    heatmapAction,
	}
}

func followingCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.Following,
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
		Name:      constants.Follow,
		Usage:     "Follow a user",
		ArgsUsage: "<username>",
		Action:    followAction,
	}
}

func unfollowCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Unfollow,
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

	if err := doGetUserHeatmap(outputSvc, forgejoSvc, cmd.Args().First()); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doGetUserHeatmap retrieves a user's activity heatmap. Extracted for testing.
func doGetUserHeatmap(out output.OutputService, svc shared.ForgejoService, username string) error {
	data, err := svc.GetUserHeatmap(username)
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(data)
}

func followingAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	if err := doListFollowing(outputSvc, forgejoSvc, cmd.Int("limit")); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doListFollowing lists users that the current user follows. Extracted for testing.
func doListFollowing(out output.OutputService, svc shared.ForgejoService, limit int) error {
	users, err := svc.ListMyFollowing(forgejo_sdk.ListFollowingOptions{
		ListOptions: forgejo_sdk.ListOptions{PageSize: limit},
	})
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(users)
}

func followAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("username is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doFollowUser(outputSvc, forgejoSvc, cmd.Args().First()); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doFollowUser follows a user. Extracted for testing.
func doFollowUser(out output.OutputService, svc shared.ForgejoService, username string) error {
	if err := svc.FollowUser(username); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Followed %s", username))
}

func unfollowAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("username is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := doUnfollowUser(outputSvc, forgejoSvc, cmd.Args().First()); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// doUnfollowUser unfollows a user. Extracted for testing.
func doUnfollowUser(out output.OutputService, svc shared.ForgejoService, username string) error {
	if err := svc.UnfollowUser(username); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Unfollowed %s", username))
}
