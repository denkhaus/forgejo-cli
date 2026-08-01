package issue

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// LabelCmd returns the issue label command.
func LabelCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Label,
		Usage:     "Manage labels on an issue",
		Aliases:   []string{"labels"},
		ArgsUsage: "<issue-numbers>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{
				Name:  "add",
				Usage: "Labels to add (comma-separated, by name or ID)",
			},
			&cli.StringFlag{
				Name:  "remove",
				Usage: "Labels to remove (comma-separated, by name or ID); a label in both --add and --remove ends up removed",
			},
			&cli.StringFlag{
				Name:  "set",
				Usage: "Replace all labels (comma-separated, by name or ID)",
			},
			&cli.StringFlag{
				Name:  "from",
				Usage: "Label to remove in atomic transition (use with --to)",
			},
			&cli.StringFlag{
				Name:  "to",
				Usage: "Label to add in atomic transition (use with --from)",
			},
		},
		Action: labelAction,
	}
}

func labelAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	// Parse issue numbers (support multi-issue: N,M,O). parseIndexes errors on
	// empty args (#93): a label action with no positional number used to silently
	// no-op (print "[]", exit 0). Surface the parser's message verbatim.
	indexes, err := parseIndexes(cmd.Args().Slice())
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	// Set labels (replace all)
	if setLabels := cmd.String("set"); setLabels != "" {
		labels := strings.Split(setLabels, ",")
		return performSetLabels(cmd, indexes, cmdCtx.Owner, cmdCtx.Repo, labels, forgejoSvc, outputSvc)
	}

	// Atomic transition: --from X --to Y
	if fromLabel := cmd.String("from"); fromLabel != "" {
		toLabel := strings.TrimSpace(cmd.String("to"))
		if toLabel == "" {
			return cli.Exit("--to is required when using --from", 1)
		}
		return performAtomicTransition(cmd, indexes, cmdCtx.Owner, cmdCtx.Repo, fromLabel, toLabel, forgejoSvc, outputSvc)
	}

	// Add and/or remove labels (batch operation)
	addLabels := cmd.String("add")
	removeLabels := cmd.String("remove")

	if addLabels == "" && removeLabels == "" {
		return cli.Exit("no label action specified (use --add, --remove, --set, or --from/--to)", 1)
	}

	return performBatchLabels(cmd, indexes, cmdCtx.Owner, cmdCtx.Repo, addLabels, removeLabels, forgejoSvc, outputSvc)
}

// parseIndexes parses multiple issue numbers from arguments. It errors on empty
// args (#93) so a label action with no positional number fails loudly instead of
// silently no-opping (print "[]", exit 0).
func parseIndexes(args []string) ([]int64, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("at least one issue number is required")
	}
	indexes := make([]int64, 0, len(args))
	for _, arg := range args {
		idx, err := strconv.ParseInt(arg, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid issue number: %s", arg)
		}
		indexes = append(indexes, idx)
	}
	return indexes, nil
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

// performAtomicTransition performs atomic label transition (--from X --to Y):
// remove --from, add --to. --to is validated+resolved up front so an unknown name
// hard-fails instead of being silently dropped while --from is removed (#69/#70).
// Existing labels are kept by ID (preserves org-scoped labels).
func performAtomicTransition(_ *cli.Command, indexes []int64, owner, repo, fromLabel, toLabel string, forgejoSvc shared.ForgejoService, outputSvc output.OutputService) error {
	toIDs, err := shared.ResolveLabelIDs(owner, repo, []string{toLabel}, forgejoSvc)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
	if len(toIDs) == 0 {
		outputSvc.PrintError(fmt.Errorf("--to label is required"))
		return cli.Exit("", 1)
	}
	toID := toIDs[0]

	results := make([]shared.LabelOperationResponse, 0, len(indexes))
	for _, index := range indexes {
		issue, err := forgejoSvc.GetIssue(owner, repo, index)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}

		// Keep current labels (by ID) except --from; add --to by ID.
		newIDs := make([]int64, 0, len(issue.Labels)+1)
		for _, l := range issue.Labels {
			if !strings.EqualFold(l.Name, fromLabel) {
				newIDs = append(newIDs, l.ID)
			}
		}
		newIDs = append(newIDs, toID)

		result, err := forgejoSvc.ReplaceIssueLabels(owner, repo, index, models.IssueLabelsOption{
			Labels: shared.ToAny(newIDs),
		})
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}

		results = append(results, shared.LabelOperationResponse{
			Status:  output.FieldSuccess,
			Action:  "transition",
			From:    fromLabel,
			To:      toLabel,
			Num:     index,
			Labels:  shared.Labels2LabelNames(result),
			Message: fmt.Sprintf("Transitioned label from '%s' to '%s'", fromLabel, toLabel),
		})
	}

	return outputSvc.Print(results)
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
