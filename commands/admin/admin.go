// Package admin provides administrator CLI commands for forgejo-cli.
package admin

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// Command returns the admin command group. Requires an administrator token.
func Command() *cli.Command {
	return &cli.Command{
		Name:  "admin",
		Usage: "Administrator operations (requires an admin token)",
		Commands: []*cli.Command{
			cronListCmd(),
			cronRunCmd(),
		},
	}
}

func cronListCmd() *cli.Command {
	return &cli.Command{
		Name:    "cron-list",
		Aliases: []string{"crons"},
		Usage:   "List scheduled cron tasks",
		Flags: []cli.Flag{
			shared.OutputFlag,
			shared.LimitFlag(20),
		},
		Action: cronListAction,
	}
}

func cronRunCmd() *cli.Command {
	return &cli.Command{
		Name:      "cron-run",
		Usage:     "Run a cron task by name",
		ArgsUsage: "<task-name>",
		Action:    cronRunAction,
	}
}

func cronListAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	tasks, err := forgejoSvc.ListCronTasks(forgejo_sdk.ListCronTaskOptions{
		ListOptions: forgejo_sdk.ListOptions{PageSize: cmd.Int("limit")},
	})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.Print(tasks)
}

func cronRunAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("cron task name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	name := cmd.Args().First()

	if err := forgejoSvc.RunCronTask(name); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	return outputSvc.PrintSuccess(fmt.Sprintf("Ran cron task %s", name))
}
