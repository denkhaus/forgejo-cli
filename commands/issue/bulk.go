package issue

import (
	"context"
	"fmt"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// BulkCmd returns the issue bulk command group.
func BulkCmd() *cli.Command {
	return &cli.Command{
		Name:  constants.Bulk,
		Usage: "Perform bulk operations on issues",
		Commands: []*cli.Command{
			bulkCloseCmd(),
			bulkLabelCmd(),
		},
	}
}

func bulkCloseCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Close,
		Usage:     "Close multiple issues",
		ArgsUsage: "<issue-number>...",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.DryRunFlag,
		},
		Action: bulkCloseAction,
	}
}

func bulkLabelCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Label,
		Usage:     "Add or remove labels on multiple issues",
		ArgsUsage: "<issue-number>...",
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.DryRunFlag,
			&cli.StringFlag{Name: "add", Usage: "Labels to add (comma-separated names)"},
			&cli.StringFlag{Name: "remove", Usage: "Labels to remove (comma-separated names or IDs)"},
		},
		Action: bulkLabelAction,
	}
}

func bulkCloseAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	indices, err := parseIssueIndices(cmd)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	closed := forgejo_sdk.StateType(constants.StateClosed)
	affected, errs := shared.BulkApply(indices, func(idx int64) error {
		if cmd.Bool("dry-run") {
			return nil
		}
		_, err := forgejoSvc.UpdateIssue(cmdCtx.Owner, cmdCtx.Repo, idx, forgejo_sdk.EditIssueOption{State: &closed})
		return err
	}, false)

	return outputSvc.Print(bulkResult("close", affected, len(indices), cmd.Bool("dry-run"), errs))
}

func bulkLabelAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	indices, err := parseIssueIndices(cmd)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	addIDs, aerr := resolveLabelIDs(forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.String("add"))
	if aerr != nil {
		outputSvc.PrintError(aerr)
		return cli.Exit("", 1)
	}
	removeIDs, rerr := resolveLabelIDs(forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, cmd.String("remove"))
	if rerr != nil {
		outputSvc.PrintError(rerr)
		return cli.Exit("", 1)
	}

	affected, errs := shared.BulkApply(indices, func(idx int64) error {
		if cmd.Bool("dry-run") {
			return nil
		}
		if len(addIDs) > 0 {
			if _, err := forgejoSvc.AddIssueLabels(cmdCtx.Owner, cmdCtx.Repo, idx, models.IssueLabelsOption{
				Labels: shared.ToAny(addIDs),
			}); err != nil {
				return err
			}
		}
		for _, lid := range removeIDs {
			if err := forgejoSvc.RemoveIssueLabel(cmdCtx.Owner, cmdCtx.Repo, idx, lid); err != nil {
				return err
			}
		}
		return nil
	}, false)

	return outputSvc.Print(bulkResult("label", affected, len(indices), cmd.Bool("dry-run"), errs))
}

// parseIssueIndices parses all positional args as issue numbers.
func parseIssueIndices(cmd *cli.Command) ([]int64, error) {
	if cmd.NArg() == 0 {
		return nil, fmt.Errorf("at least one issue number is required")
	}
	indices := make([]int64, 0, cmd.NArg())
	for _, a := range cmd.Args().Slice() {
		idx, err := shared.ParseIndex(a)
		if err != nil {
			return nil, fmt.Errorf("invalid issue number %q: %w", a, err)
		}
		indices = append(indices, idx)
	}
	return indices, nil
}

// resolveLabelIDs resolves a comma-separated label list (names or IDs) to IDs.
// It delegates to the shared canonical resolver used by every label-applying
// path (issue create, pr create) for consistent name→ID resolution (#70).
func resolveLabelIDs(svc shared.ForgejoService, owner, repo, csv string) ([]int64, error) {
	return shared.ResolveLabelIDs(owner, repo, shared.ParseIDList(csv), svc)
}

// bulkResult builds the JSON result for a bulk operation.
func bulkResult(action string, affected, total int, dryRun bool, errs []error) map[string]any {
	result := map[string]any{
		Action:     action,
		"affected": affected,
		"total":    total,
		"dry_run":  dryRun,
	}
	if len(errs) > 0 {
		messages := make([]string, 0, len(errs))
		for _, e := range errs {
			messages = append(messages, e.Error())
		}
		result["errors"] = messages
	}
	return result
}
