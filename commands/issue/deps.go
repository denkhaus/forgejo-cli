package issue

import (
	"context"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// DepsCmd returns the issue dependencies command.
func DepsCmd() *cli.Command {
	return &cli.Command{
		Name:      "deps",
		Usage:     "View issue dependencies",
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.BoolFlag{
				Name:  "deep",
				Usage: "Show full dependency chain with issue states",
			},
		},
		Action: depsAction,
	}
}

func depsAction(ctx context.Context, cmd *cli.Command) error {
	if cmd.NArg() == 0 {
		return cli.Exit("issue number is required", 1)
	}

	repoRef := cmd.String("repo")
	if repoRef == "" {
		return cli.Exit("repository is required (use --repo or FORGEJO_REPO)", 1)
	}

	owner, repo, err := shared.ParseRepoRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	index, err := shared.ParseIndex(cmd.Args().First())
	if err != nil {
		return cli.Exit("invalid issue number", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	deep := cmd.Bool("deep")

	if deep {
		return showDeepDeps(outputSvc, forgejoSvc, owner, repo, index)
	}

	return showSimpleDeps(outputSvc, forgejoSvc, owner, repo, index)
}

// showSimpleDeps shows just the dependency IDs.
func showSimpleDeps(outputSvc output.OutputService, forgejoSvc shared.ForgejoService, owner, repo string, index int64) error {
	deps, err := forgejoSvc.GetDependencies(owner, repo, index)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}

	result := map[string]any{
		"num": index,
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
			"num":   dep.Index,
			"state": string(dep.State),
			"title": dep.Title,
		})
	}

	blockingDeep := make([]map[string]any, 0, len(blocking))
	for _, dep := range blocking {
		blockingDeep = append(blockingDeep, map[string]any{
			"num":   dep.Index,
			"state": string(dep.State),
			"title": dep.Title,
		})
	}

	result := map[string]any{
		"num": index,
		"deps": map[string]any{
			"blocked_by": blockedByDeep,
			"blocking":   blockingDeep,
		},
	}

	return outputSvc.Print(result)
}
