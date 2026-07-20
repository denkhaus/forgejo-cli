// Package admin provides administrator CLI commands for forgejo-cli.
package admin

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

// Command returns the admin command group. Requires an administrator token.
func Command() *cli.Command {
	return &cli.Command{
		Name:  constants.Admin,
		Usage: "Administrator operations (requires an admin token)",
		Commands: []*cli.Command{
			cronListCmd(),
			cronRunCmd(),
		},
	}
}

func cronListCmd() *cli.Command {
	return &cli.Command{
		Name:    constants.CronList,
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
		Name:      constants.CronRun,
		Usage:     "Run a cron task by name",
		ArgsUsage: "<task-name>",
		Action:    cronRunAction,
	}
}

func cronListAction(ctx context.Context, cmd *cli.Command) error {
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)
	outputSvc.SetFormat(output.Format(cmd.String("output")))

	if err := performCronList(outputSvc, forgejoSvc, cmd.Int("limit")); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// performCronList lists cron tasks using the provided services. Extracted for testing.
func performCronList(out output.OutputService, svc shared.ForgejoService, limit int) error {
	return doListCronTasks(out, svc, limit)
}

// doListCronTasks lists cron tasks. Extracted for testing.
func doListCronTasks(out output.OutputService, svc shared.ForgejoService, limit int) error {
	tasks, err := svc.ListCronTasks(forgejo_sdk.ListCronTaskOptions{
		ListOptions: forgejo_sdk.ListOptions{PageSize: limit},
	})
	if err != nil {
		out.PrintError(err)
		return err
	}
	return out.Print(tasks)
}

func cronRunAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("cron task name is required", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := performCronRun(outputSvc, forgejoSvc, cmd.Args().First()); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// performCronRun runs a cron task using the provided services. Extracted for testing.
func performCronRun(out output.OutputService, svc shared.ForgejoService, name string) error {
	return doRunCronTask(out, svc, name)
}

// doRunCronTask runs a cron task. Extracted for testing.
func doRunCronTask(out output.OutputService, svc shared.ForgejoService, name string) error {
	if err := svc.RunCronTask(name); err != nil {
		out.PrintError(err)
		return err
	}
	return out.PrintSuccess(fmt.Sprintf("Ran cron task %s", name))
}
