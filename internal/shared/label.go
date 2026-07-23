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
// Numeric entries are used as-is; names are resolved against the repo's labels
// (case-insensitively) in a single lookup.
//
// This is the canonical resolver shared by every label-applying path that
// resolves client-side (issue create, pr create, issue bulk). Unknown names are
// collected and reported TOGETHER in one error, so the user sees every invalid
// label at once instead of one at a time (#69). Resolution is a hard fail only —
// there is intentionally no "warn and proceed" mode, since applying a partial
// label set would leave the issue/PR in a wrong state (cf. the #65/#70
// silent-skip fix).
func ResolveLabelIDs(owner, repo string, labels []string, svc ForgejoService) ([]int64, error) {
	names := make([]string, 0, len(labels))
	for _, l := range labels {
		if l = strings.TrimSpace(l); l != "" {
			names = append(names, l)
		}
	}
	if len(names) == 0 {
		return []int64{}, nil
	}

	repoLabels, err := svc.ListRepoLabels(owner, repo, forgejo_sdk.ListLabelsOptions{})
	if err != nil {
		return nil, err
	}
	byName := make(map[string]int64, len(repoLabels))
	for _, l := range repoLabels {
		byName[strings.ToLower(l.Name)] = l.ID
	}

	ids := make([]int64, 0, len(names))
	var unknown []string
	for _, l := range names {
		if id, perr := ParseIndex(l); perr == nil {
			ids = append(ids, id) // numeric IDs pass through unchecked
			continue
		}
		if id, ok := byName[strings.ToLower(l)]; ok {
			ids = append(ids, id)
			continue
		}
		unknown = append(unknown, l)
	}
	if len(unknown) > 0 {
		return nil, fmt.Errorf("label(s) not found: %s", strings.Join(unknown, ", "))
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

// ResolveLabelRefFromLabelsOrRepo resolves a label name or numeric ID to a label
// ID, checking the resource's current labels first (which includes org-scoped
// labels) and falling back to the repo's labels. Shared by the issue/pr label
// --remove paths, which resolve a label that is already on the issue/PR.
func ResolveLabelRefFromLabelsOrRepo(owner, repo, ref string, current []*models.Label, svc ForgejoService) (int64, error) {
	if id, err := ParseIndex(ref); err == nil {
		return id, nil
	}
	for _, l := range current {
		if strings.EqualFold(l.Name, ref) {
			return l.ID, nil
		}
	}
	return ResolveLabelName(owner, repo, ref, svc)
}

// FilterNames drops entries equal to excludeName (case-insensitive) from a slice
// of label names. Shared by the issue/pr label --remove paths.
func FilterNames(names []string, excludeName string) []string {
	out := make([]string, 0, len(names))
	for _, n := range names {
		if !strings.EqualFold(n, excludeName) {
			out = append(out, n)
		}
	}
	return out
}
