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

// ResolveLabelIDs resolves a list of label names and/or numeric IDs to label IDs.
// Numeric entries are used as-is; names are resolved via ResolveLabelName.
//
// This is the canonical resolver shared by every label-applying path (issue
// create, pr create, issue bulk --add, issue label). Resolving client-side means
// an unknown label name fails loudly here instead of being silently skipped by
// Forgejo's labels endpoint — see #70.
func ResolveLabelIDs(owner, repo string, labels []string, svc ForgejoService) ([]int64, error) {
	ids := make([]int64, 0, len(labels))
	for _, l := range labels {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		if id, err := ParseIndex(l); err == nil {
			ids = append(ids, id)
			continue
		}
		id, err := ResolveLabelName(owner, repo, l, svc)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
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
