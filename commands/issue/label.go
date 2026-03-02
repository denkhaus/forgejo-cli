package issue

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/forgejo"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/urfave/cli/v3"
)

// LabelCmd returns the issue label command.
func LabelCmd() *cli.Command {
	return &cli.Command{
		Name:      "label",
		Usage:     "Manage labels on an issue",
		Aliases:   []string{"labels"},
		ArgsUsage: "<issue-number>",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "repo",
				Usage:   "Repository in owner/repo format",
				Sources: cli.EnvVars("FORGEJO_REPO"),
			},
			&cli.StringFlag{
				Name:  "add",
				Usage: "Labels to add (comma-separated, by name or ID)",
			},
			&cli.StringFlag{
				Name:  "remove",
				Usage: "Label to remove (by name or ID)",
			},
			&cli.StringFlag{
				Name:  "set",
				Usage: "Replace all labels (comma-separated, by name or ID)",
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

	owner, repo, err := parseRepoRef(repoRef)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	index, err := parseIndex(cmd.Args().First())
	if err != nil {
		return cli.Exit("invalid issue number", 1)
	}

	forgejoSvc := di.MustInvoke[forgejo.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	// Set labels (replace all)
	if setLabels := cmd.String("set"); setLabels != "" {
		labels := strings.Split(setLabels, ",")
		opts := models.IssueLabelsOption{
			Labels: stringsToAny(labels),
		}
		result, err := forgejoSvc.ReplaceIssueLabels(owner, repo, index, opts)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}

		if outputSvc.IsJSONMode() {
			return outputSvc.Print(result)
		}
		outputSvc.PrintSuccess(fmt.Sprintf("Set labels on issue #%d", index))
		return nil
	}

	// Add labels
	if addLabels := cmd.String("add"); addLabels != "" {
		labels := strings.Split(addLabels, ",")
		opts := models.IssueLabelsOption{
			Labels: stringsToAny(labels),
		}
		result, err := forgejoSvc.AddIssueLabels(owner, repo, index, opts)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}

		if outputSvc.IsJSONMode() {
			return outputSvc.Print(result)
		}
		outputSvc.PrintSuccess(fmt.Sprintf("Added labels to issue #%d", index))
		return nil
	}

	// Remove label
	if removeLabel := cmd.String("remove"); removeLabel != "" {
		// Try to parse as ID first, then resolve by name
		var labelID int64
		if id, err := strconv.ParseInt(removeLabel, 10, 64); err == nil {
			labelID = id
		} else {
			// Resolve label name to ID
			labelID, err = resolveLabelName(owner, repo, removeLabel, forgejoSvc)
			if err != nil {
				outputSvc.PrintError(err)
				return cli.Exit("", 1)
			}
		}

		err := forgejoSvc.RemoveIssueLabel(owner, repo, index, labelID)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}

		outputSvc.PrintSuccess(fmt.Sprintf("Removed label from issue #%d", index))
		return nil
	}

	return cli.Exit("no label action specified (use --add, --remove, or --set)", 1)
}

// stringsToAny converts a string slice to []any for models.IssueLabelsOption
func stringsToAny(s []string) []any {
	result := make([]any, len(s))
	for i, v := range s {
		result[i] = v
	}
	return result
}

// resolveLabelName resolves a label name to its ID.
func resolveLabelName(owner, repo, name string, forgejoSvc forgejo.ForgejoService) (int64, error) {
	labels, err := forgejoSvc.ListRepoLabels(owner, repo, forgejo_sdk.ListLabelsOptions{})
	if err != nil {
		return 0, err
	}

	for _, label := range labels {
		if strings.EqualFold(label.Name, name) {
			return label.ID, nil
		}
	}

	return 0, fmt.Errorf("label '%s' not found", name)
}
