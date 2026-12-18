// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import (
	"fmt"
	"strings"

	forgejo_sdk "github.com/denkhaus/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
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
//
// A numeric ref is returned as-is with no existence check, mirroring the add-side
// resolver (ResolveLabelIDs): use a numeric ID to target an org-scoped label that
// isn't in the repo's label list, at the cost of sending a nonexistent ID straight
// to the server.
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

// PerformBatchLabels applies add/remove labels across multiple resources
// atomically with respect to unknown labels (#89). It resolves every add label
// (ResolveLabelIDs) and every remove ref against EACH resource's current labels
// (ResolveLabelRefFromLabelsOrRepo) BEFORE mutating anything; if any add label
// or remove ref is unknown on any resource, it returns one error naming all
// unknowns and mutates nothing — so a partial state across resources is
// impossible. (Server errors mid-apply are still possible; Forgejo offers no
// multi-resource label transaction.)
//
// fetchLabels returns a resource's current labels by index (issue wraps
// GetIssue().Labels; pr wraps GetPullRequest().Labels). successStatus is the
// value placed in each response's Status — the caller passes output.FieldSuccess
// rather than importing output here, because internal/output already imports
// internal/shared (an import cycle otherwise). noun ("issue"/"PR") is used only
// in result messages.
func PerformBatchLabels(
	indexes []int64, owner, repo string,
	addLabels, removeLabels []string,
	fetchLabels func(int64) ([]*models.Label, error),
	svc ForgejoService,
	successStatus, noun string,
) ([]LabelOperationResponse, error) {
	// Phase 0: resolve add labels once, up front (all unknowns reported together).
	addIDs, err := ResolveLabelIDs(owner, repo, addLabels, svc)
	if err != nil {
		return nil, err
	}

	removeRefs := trimLabelRefs(removeLabels)
	hasAdd := len(addIDs) > 0
	hasRemove := len(removeRefs) > 0

	type resolved struct {
		current   []*models.Label
		removeIDs []int64
	}
	plan := make([]resolved, len(indexes))

	// Phase 1: resolve — fetch every resource's current labels and resolve all
	// remove refs. Collect every DISTINCT unknown remove ref across the whole
	// batch. No mutation happens in this phase.
	var unknown []string
	seenUnknown := make(map[string]bool)
	for i, index := range indexes {
		current, ferr := fetchLabels(index)
		if ferr != nil {
			return nil, ferr
		}
		plan[i].current = current

		rids, unresolved := resolveRemoveRefs(owner, repo, removeRefs, current, svc)
		plan[i].removeIDs = rids
		for _, ref := range unresolved {
			unknown = appendUnknown(unknown, seenUnknown, ref)
		}
	}
	if len(unknown) > 0 {
		return nil, fmt.Errorf("label(s) not found: %s", strings.Join(unknown, ", "))
	}

	// Phase 2: apply — reached only if every add label and remove ref resolved.
	results := make([]LabelOperationResponse, 0, len(indexes))
	for i, index := range indexes {
		// Track the label view with IDs so removed labels are dropped by their
		// resolved ID. A numeric --remove ref (e.g. "5") never equals a label name,
		// so filtering by ref string would leave the removed label in the response
		// Labels (#91); matching by ID is correct for both name and numeric refs.
		current := plan[i].current
		if hasAdd {
			updated, aerr := svc.AddIssueLabels(owner, repo, index, models.IssueLabelsOption{
				Labels: ToAny(addIDs),
			})
			if aerr != nil {
				return nil, aerr
			}
			current = updated
		}

		removed := make(map[int64]bool, len(plan[i].removeIDs))
		for _, rid := range plan[i].removeIDs {
			if rerr := svc.RemoveIssueLabel(owner, repo, index, rid); rerr != nil {
				return nil, rerr
			}
			removed[rid] = true
		}
		currentNames := make([]string, 0, len(current))
		for _, l := range current {
			if !removed[l.ID] {
				currentNames = append(currentNames, l.Name)
			}
		}

		result := LabelOperationResponse{
			Status: successStatus,
			Num:    index,
			Labels: currentNames,
		}
		switch {
		case hasAdd && hasRemove:
			result.Action = "batch"
			result.Message = "Labels added and removed"
		case hasAdd:
			result.Action = "add"
			result.Message = fmt.Sprintf("Labels added to %s", noun)
		default:
			result.Action = "remove"
			result.Message = fmt.Sprintf("Labels removed from %s", noun)
		}
		results = append(results, result)
	}
	return results, nil
}

// trimLabelRefs drops empty entries and surrounding whitespace from label refs.
func trimLabelRefs(refs []string) []string {
	trimmed := make([]string, 0, len(refs))
	for _, ref := range refs {
		if ref = strings.TrimSpace(ref); ref != "" {
			trimmed = append(trimmed, ref)
		}
	}
	return trimmed
}

// resolveRemoveRefs resolves every --remove ref against a resource's current
// labels (ResolveLabelRefFromLabelsOrRepo). It returns the distinct label IDs
// to drop and the refs that resolved nowhere. Equivalent refs ("wontfix" and
// its numeric ID "2", or a name repeated) collapse to one ID, so the apply
// phase never issues a non-idempotent DELETE twice (#91).
func resolveRemoveRefs(owner, repo string, refs []string, current []*models.Label, svc ForgejoService) (removeIDs []int64, unknown []string) {
	removeIDs = make([]int64, 0, len(refs))
	seenID := make(map[int64]bool, len(refs))
	for _, ref := range refs {
		id, err := ResolveLabelRefFromLabelsOrRepo(owner, repo, ref, current, svc)
		if err != nil {
			unknown = append(unknown, ref)
			continue
		}
		if seenID[id] {
			continue
		}
		seenID[id] = true
		removeIDs = append(removeIDs, id)
	}
	return removeIDs, unknown
}

// appendUnknown adds ref to unknown unless seen already collected it.
func appendUnknown(unknown []string, seen map[string]bool, ref string) []string {
	if seen[ref] {
		return unknown
	}
	seen[ref] = true
	return append(unknown, ref)
}
