package issue

import (
	"context"
	"strings"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
	"github.com/urfave/cli/v3"
)

// LabelCmd returns the issue label command.
func LabelCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Label,
		Usage:     "Manage labels on an issue",
		Aliases:   []string{"labels"},
		ArgsUsage: "<issue-numbers>",
		Flags:     shared.LabelFlags(),
		Action:    labelAction,
	}
}

func labelAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	// Parse issue numbers (space-separated: N N ...). ParseIndexes errors on
	// empty args (#93): a label action with no positional number used to silently
	// no-op (print "[]", exit 0). Surface the parser's message verbatim.
	indexes, err := shared.ParseIndexes(cmd.Args().Slice(), "issue")
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	// The action flags are validated as one operation before anything touches
	// the server (#160): --from/--to belong together and may carry extra
	// --add/--remove labels, --set excludes every other action flag.
	action, err := shared.ParseLabelAction(cmd)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	switch action.Kind {
	case shared.LabelActionSet:
		return performSetLabels(cmd, indexes, cmdCtx.Owner, cmdCtx.Repo, strings.Split(action.Set, ","), forgejoSvc, outputSvc)
	case shared.LabelActionTransition:
		return performLabelTransition(indexes, cmdCtx.Owner, cmdCtx.Repo, action, forgejoSvc, outputSvc)
	default:
		return performBatchLabels(cmd, indexes, cmdCtx.Owner, cmdCtx.Repo, action.Add, action.Remove, forgejoSvc, outputSvc)
	}
}

// performSetLabels replaces all labels on each issue with the given set.
// Labels are validated+resolved to IDs once up front, so every unknown name is
// reported in a single hard-fail BEFORE any issue is touched (#69).
func performSetLabels(_ *cli.Command, indexes []int64, owner, repo string, labels []string, forgejoSvc shared.ForgejoService, outputSvc output.OutputService) error {
	labelIDs, err := shared.ResolveLabelIDs(owner, repo, labels, forgejoSvc)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	opts := models.IssueLabelsOption{Labels: shared.ToAny(labelIDs)}

	results := make([]shared.LabelOperationResponse, 0, len(indexes))
	for _, index := range indexes {
		result, err := forgejoSvc.ReplaceIssueLabels(owner, repo, index, opts)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}

		results = append(results, shared.LabelOperationResponse{
			Status: output.FieldSuccess,
			Action: "set",
			Num:    index,
			Labels: shared.Labels2LabelNames(result),
		})
	}

	return outputSvc.Print(results)
}

// performLabelTransition runs the --from/--to transition, with optional extra
// --add/--remove labels, on each issue in one replacement per issue.
// Delegates to shared.PerformLabelTransition, which hard-fails before any
// mutation when --from is unknown or not on an issue (#160).
func performLabelTransition(indexes []int64, owner, repo string, action *shared.LabelAction, forgejoSvc shared.ForgejoService, outputSvc output.OutputService) error {
	responses, err := shared.PerformLabelTransition(
		indexes, owner, repo, action.From, action.To,
		shared.ParseIDList(action.Add), shared.ParseIDList(action.Remove),
		func(index int64) ([]*models.Label, error) {
			issue, ferr := forgejoSvc.GetIssue(owner, repo, index)
			if ferr != nil {
				return nil, ferr
			}
			return issue.Labels, nil
		},
		forgejoSvc,
		output.FieldSuccess,
		"issue",
	)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.Print(responses)
}

// performBatchLabels performs batch add/remove label operations across one or
// more issues. All add labels and all remove refs are resolved against every
// issue's current labels BEFORE any mutation; if any is unknown the whole batch
// aborts with no partial state (#89). Delegates to shared.PerformBatchLabels.
func performBatchLabels(_ *cli.Command, indexes []int64, owner, repo, addLabelsStr, removeLabelsStr string, forgejoSvc shared.ForgejoService, outputSvc output.OutputService) error {
	responses, err := shared.PerformBatchLabels(
		indexes, owner, repo,
		shared.ParseIDList(addLabelsStr), shared.ParseIDList(removeLabelsStr),
		func(index int64) ([]*models.Label, error) {
			issue, ferr := forgejoSvc.GetIssue(owner, repo, index)
			if ferr != nil {
				return nil, ferr
			}
			return issue.Labels, nil
		},
		forgejoSvc,
		output.FieldSuccess,
		"issue",
	)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	return outputSvc.Print(responses)
}

// filterLabelByName and the single-form resolveLabelID helper were removed: the
// from-current-labels resolver is shared as ResolveLabelRefFromLabelsOrRepo
// (shared with the pr path), and remove-side filtering is now inline by resolved
// ID in shared.PerformBatchLabels.
