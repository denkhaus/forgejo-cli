package issue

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

// DepsCmd returns the issue dependencies command group.
func DepsCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Deps,
		Usage: "Manage issue dependencies",
		Commands: []*cli.Command{
			depsViewCmd(),
			depsAddCmd(),
			depsRemoveCmd(),
			depsClearCmd(),
		},
	}
}

// depsViewCmd returns the deps view subcommand.
func depsViewCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.View,
		Aliases:   []string{"v"},
		Usage:     "View issue dependencies",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.DeepFlag,
		},
		Action: depsViewAction,
	}
}

// depsAddCmd returns the deps add subcommand.
func depsAddCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Add,
		Usage:     "Add one or more dependencies to an issue",
		ArgsUsage: "<issue-number> <dependency>...",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringSliceFlag{
				Name:  "depends-on",
				Usage: "Issue number this issue depends on (repeatable)",
			},
		},
		Action: depsAddAction,
	}
}

// depsRemoveCmd returns the deps remove subcommand.
func depsRemoveCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Remove,
		Aliases:   []string{"rm"},
		Usage:     "Remove one or more dependencies from an issue",
		ArgsUsage: "<issue-number> <dependency>...",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringSliceFlag{
				Name:  "depends-on",
				Usage: "Issue number to remove as a dependency (repeatable)",
			},
		},
		Action: depsRemoveAction,
	}
}

// depsClearCmd returns the deps clear subcommand.
func depsClearCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Clear,
		Usage:     "Remove all dependencies from an issue",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.BoolFlag{
				Name:  "all",
				Usage: "Also remove reverse dependencies (issues that depend on this one)",
			},
		},
		Action: depsClearAction,
	}
}

func depsViewAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if cmd.Bool("deep") {
		return showDeepDeps(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index)
	}

	return showSimpleDeps(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index)
}

func depsAddAction(ctx context.Context, cmd *cli.Command) error {
	return applyDependencyAction(ctx, cmd, "added", func(svc shared.ForgejoService, owner, repo string, issue, dep int64) error {
		return svc.CreateIssueDependency(owner, repo, issue, dep)
	})
}

func depsRemoveAction(ctx context.Context, cmd *cli.Command) error {
	return applyDependencyAction(ctx, cmd, "removed", func(svc shared.ForgejoService, owner, repo string, issue, dep int64) error {
		return svc.RemoveIssueDependency(owner, repo, issue, dep)
	})
}

// applyDependencyAction runs an add or remove for each collected dependency.
func applyDependencyAction(ctx context.Context, cmd *cli.Command, status string, op func(shared.ForgejoService, string, string, int64, int64) error) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	deps, err := collectDependencyIDs(cmd)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if len(deps) == 0 {
		return cli.Exit("at least one dependency is required (positional args or --depends-on)", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	results := make([]map[string]any, 0, len(deps))
	for _, dep := range deps {
		if err := op(forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index, dep); err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
		results = append(results, map[string]any{
			Issue:              cmdCtx.Index,
			"depends_on":       dep,
			output.FieldStatus: status,
		})
	}

	return outputSvc.Print(results)
}

func depsClearAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, true)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	if err := forgejoSvc.ClearIssueDependencies(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index); err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	result := map[string]any{
		"issue":  cmdCtx.Index,
		"status": "cleared",
		"scope":  "depends-on",
	}

	if cmd.Bool("all") {
		reverse, rerr := forgejoSvc.ListIssueBlockedBy(cmdCtx.Owner, cmdCtx.Repo, cmdCtx.Index)
		if rerr != nil {
			outputSvc.PrintError(rerr)
			return cli.Exit("", 1)
		}
		removed := 0
		for _, b := range reverse {
			if err := forgejoSvc.RemoveIssueDependency(cmdCtx.Owner, cmdCtx.Repo, b.Index, cmdCtx.Index); err != nil {
				outputSvc.PrintError(err)
				return cli.Exit("", 1)
			}
			removed++
		}
		result["scope"] = "all"
		result["reverse_removed"] = removed
	}

	return outputSvc.Print(result)
}

// collectDependencyIDs gathers dependency issue numbers from positional args
// (after the issue number) and the repeatable --depends-on flag.
func collectDependencyIDs(cmd *cli.Command) ([]int64, error) {
	var ids []int64

	if cmd.NArg() > 1 {
		for _, a := range cmd.Args().Slice()[1:] {
			id, err := shared.ParseIndex(a)
			if err != nil {
				return nil, fmt.Errorf("invalid dependency number %q: %w", a, err)
			}
			ids = append(ids, id)
		}
	}

	for _, a := range cmd.StringSlice("depends-on") {
		id, err := shared.ParseIndex(a)
		if err != nil {
			return nil, fmt.Errorf("invalid dependency number %q: %w", a, err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}

// showSimpleDeps shows just the dependency IDs.
func showSimpleDeps(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64) error {
	deps, err := forgejoSvc.GetDependencies(owner, repo, index)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	result := map[string]any{
		output.FieldNum: index,
		"deps": map[string]any{
			"blocked_by": deps.BlockedBy,
			"blocking":   deps.Blocking,
		},
	}

	return outputSvc.Print(result)
}

// showDeepDeps shows full dependency chain with issue states.
func showDeepDeps(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64) error {
	// Fetch blocking dependencies (issues this issue depends on)
	blockedBy, err := forgejoSvc.ListIssueDependencies(owner, repo, index, forgejo_sdk.ListDependenciesOptions{})
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Fetch blocked issues (issues that depend on this one)
	blocking, err := forgejoSvc.ListIssueBlockedBy(owner, repo, index)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	// Build deep dependency info with states
	blockedByDeep := make([]map[string]any, 0, len(blockedBy))
	for _, dep := range blockedBy {
		blockedByDeep = append(blockedByDeep, map[string]any{
			output.FieldNum:   dep.Index,
			output.FieldState: string(dep.State),
			output.FieldTitle: dep.Title,
		})
	}

	blockingDeep := make([]map[string]any, 0, len(blocking))
	for _, dep := range blocking {
		blockingDeep = append(blockingDeep, map[string]any{
			output.FieldNum:   dep.Index,
			output.FieldState: string(dep.State),
			output.FieldTitle: dep.Title,
		})
	}

	result := map[string]any{
		output.FieldNum: index,
		"deps": map[string]any{
			"blocked_by": blockedByDeep,
			"blocking":   blockingDeep,
		},
	}

	return outputSvc.Print(result)
}
