package issue

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// LabelCmd returns the issue label command.
func LabelCmd() *cli.Command {
	return &cli.Command{
		Name:      "label",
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
				Usage: "Labels to remove (comma-separated, by name or ID)",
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

	// Parse issue numbers (support multi-issue: N,M,O)
	indexes, err := parseIndexes(cmd.Args().Slice())
	if err != nil {
		return cli.Exit("invalid issue number(s)", 1)
	}

	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	// Set labels (replace all)
	if setLabels := cmd.String("set"); setLabels != "" {
		labels := strings.Split(setLabels, ",")
		return performSetLabels(cmd, indexes, owner, repo, labels, forgejoSvc, outputSvc)
	}

	// Atomic transition: --from X --to Y
	if fromLabel := cmd.String("from"); fromLabel != "" {
		toLabel := cmd.String("to")
		if toLabel == "" {
			return cli.Exit("--to is required when using --from", 1)
		}
		return performAtomicTransition(cmd, indexes, owner, repo, fromLabel, toLabel, forgejoSvc, outputSvc)
	}

	// Add and/or remove labels (batch operation)
	addLabels := cmd.String("add")
	removeLabels := cmd.String("remove")

	if addLabels == "" && removeLabels == "" {
		return cli.Exit("no label action specified (use --add, --remove, --set, or --from/--to)", 1)
	}

	return performBatchLabels(cmd, indexes, owner, repo, addLabels, removeLabels, forgejoSvc, outputSvc)
}

// parseIndexes parses multiple issue numbers from arguments.
func parseIndexes(args []string) ([]int64, error) {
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

// performSetLabels performs the set labels operation.
func performSetLabels(_ *cli.Command, indexes []int64, owner, repo string, labels []string, forgejoSvc shared.ForgejoService, outputSvc output.OutputService) error {
	opts := models.IssueLabelsOption{
		Labels: shared.StringsToAny(labels),
	}

	results := make([]map[string]any, 0, len(indexes))
	for _, index := range indexes {
		result, err := forgejoSvc.ReplaceIssueLabels(owner, repo, index, opts)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}

		results = append(results, map[string]any{
			"status": "success",
			"action": "set",
			"num":    index,
			"labels": shared.Labels2LabelNames(result),
		})
	}

	return outputSvc.Print(results)
}

// performAtomicTransition performs atomic label transition (--from X --to Y).
func performAtomicTransition(_ *cli.Command, indexes []int64, owner, repo, fromLabel, toLabel string, forgejoSvc shared.ForgejoService, outputSvc output.OutputService) error {
	results := make([]map[string]any, 0, len(indexes))
	for _, index := range indexes {
		// First, get current labels
		issue, err := forgejoSvc.GetIssue(owner, repo, index)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}

		// Build new label list without 'from' label, with 'to' label
		newLabels := filterLabel(issue.Labels, fromLabel)
		newLabels = append(newLabels, toLabel)

		// Replace all labels
		opts := models.IssueLabelsOption{
			Labels: shared.StringsToAny(newLabels),
		}
		result, err := forgejoSvc.ReplaceIssueLabels(owner, repo, index, opts)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}

		results = append(results, map[string]any{
			"status":  "success",
			"action":  "transition",
			"from":    fromLabel,
			"to":      toLabel,
			"num":     index,
			"labels":  shared.Labels2LabelNames(result),
			"message": fmt.Sprintf("Transitioned label from '%s' to '%s'", fromLabel, toLabel),
		})
	}

	return outputSvc.Print(results)
}

// performBatchLabels performs batch add/remove label operations.
func performBatchLabels(_ *cli.Command, indexes []int64, owner, repo, addLabelsStr, removeLabelsStr string, forgejoSvc shared.ForgejoService, outputSvc output.OutputService) error {
	results := make([]map[string]any, 0, len(indexes))

	for _, index := range indexes {
		// Get current labels first
		issue, err := forgejoSvc.GetIssue(owner, repo, index)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}

		// Start with current labels
		currentLabels := shared.Labels2LabelNames(issue.Labels)

		// Add labels
		if addLabelsStr != "" {
			addLabels := strings.Split(addLabelsStr, ",")
			for _, label := range addLabels {
				label = strings.TrimSpace(label)
				if !containsLabel(currentLabels, label) {
					currentLabels = append(currentLabels, label)
				}
			}

			opts := models.IssueLabelsOption{
				Labels: shared.StringsToAny(currentLabels),
			}
			issue.Labels, err = forgejoSvc.AddIssueLabels(owner, repo, index, opts)
			if err != nil {
				outputSvc.PrintError(err)
				return cli.Exit("", 1)
			}
			currentLabels = shared.Labels2LabelNames(issue.Labels)
		}

		// Remove labels
		if removeLabelsStr != "" {
			removeLabels := strings.Split(removeLabelsStr, ",")
			for _, labelToRemove := range removeLabels {
				labelToRemove = strings.TrimSpace(labelToRemove)

				// Resolve label name to ID
				labelID, err := resolveLabelID(owner, repo, labelToRemove, forgejoSvc)
				if err != nil {
					outputSvc.PrintError(err)
					return cli.Exit("", 1)
				}

				if err := forgejoSvc.RemoveIssueLabel(owner, repo, index, labelID); err != nil {
					outputSvc.PrintError(err)
					return cli.Exit("", 1)
				}
				currentLabels = filterLabelByName(currentLabels, labelToRemove)
			}
		}

		result := map[string]any{
			"status": "success",
			"num":    index,
			"labels": currentLabels,
		}

		if addLabelsStr != "" && removeLabelsStr != "" { //nolint:gocritic
			result["action"] = "batch"
			result["message"] = "Labels added and removed"
		} else if addLabelsStr != "" {
			result["action"] = "add"
			result["message"] = "Labels added to issue"
		} else {
			result["action"] = "remove"
			result["message"] = "Labels removed from issue"
		}

		results = append(results, result)
	}

	return outputSvc.Print(results)
}

// filterLabel filters out a label by name from a slice of labels.
func filterLabel(labels []*models.Label, excludeName string) []string {
	result := make([]string, 0, len(labels))
	for _, label := range labels {
		if !strings.EqualFold(label.Name, excludeName) {
			result = append(result, label.Name)
		}
	}
	return result
}

// filterLabelByName filters out a label by name from a slice of label names.
func filterLabelByName(labels []string, excludeName string) []string {
	result := make([]string, 0, len(labels))
	for _, label := range labels {
		if !strings.EqualFold(label, excludeName) {
			result = append(result, label)
		}
	}
	return result
}

// containsLabel checks if a label name exists in a slice.
func containsLabel(labels []string, name string) bool {
	for _, label := range labels {
		if strings.EqualFold(label, name) {
			return true
		}
	}
	return false
}

// resolveLabelID resolves a label name or ID to a label ID.
func resolveLabelID(owner, repo, labelRef string, forgejoSvc shared.ForgejoService) (int64, error) {
	// Try parsing as ID first
	if id, err := strconv.ParseInt(labelRef, 10, 64); err == nil {
		return id, nil
	}

	// Resolve by name
	return shared.ResolveLabelName(owner, repo, labelRef, forgejoSvc)
}
