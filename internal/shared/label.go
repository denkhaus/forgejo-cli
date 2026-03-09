// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import (
	"fmt"
	"strings"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// ResolveLabelName resolves a label name to its ID.
func ResolveLabelName(owner, repo, name string, svc ForgejoService) (int64, error) {
	labels, err := svc.ListRepoLabels(owner, repo, forgejo_sdk.ListLabelsOptions{})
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

// Labels2LabelNames extracts label names from a slice of labels.
func Labels2LabelNames(labels []*models.Label) []string {
	if labels == nil {
		return []string{}
	}
	names := make([]string, 0, len(labels))
	for _, l := range labels {
		names = append(names, l.Name)
	}
	return names
}
