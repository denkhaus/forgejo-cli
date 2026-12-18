// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
)

// PerformLabelTransition runs an atomic label transition (--from X --to Y,
// optionally with extra --add/--remove labels) across one or more resources.
// Every resource ends with exactly one request: its current labels, plus --to
// and --add, minus --from and --remove, sent as one replacement. Removing
// wins over adding, so a label named by both ends up removed.
//
// Like PerformBatchLabels it is all-or-nothing with respect to validation
// (#89, #160). --to and --add are resolved up front; then every resource is
// fetched and --from/--remove are resolved against its current labels BEFORE
// anything is mutated. --from must be present on every resource: an unknown or
// missing --from is an error that names every offender, so the transition can
// no longer report a transition that did not happen. (Server errors mid-apply
// are still possible; Forgejo offers no multi-resource label transaction.)
//
// fetchLabels returns a resource's current labels by index (issue wraps
// GetIssue().Labels; pr wraps GetPullRequest().Labels). successStatus is the
// value placed in each response's Status (see PerformBatchLabels for why the
// caller passes it); noun ("issue"/"PR") is used only in result messages.
func PerformLabelTransition(
	indexes []int64, owner, repo string,
	from, to string, addLabels, removeLabels []string,
	fetchLabels func(int64) ([]*models.Label, error),
	svc ForgejoService,
	successStatus, noun string,
) ([]LabelOperationResponse, error) {
	to = strings.TrimSpace(to)
	if to == "" {
		return nil, errors.New("--to label is required")
	}

	addRefs := trimLabelRefs(addLabels)
	removeRefs := trimLabelRefs(removeLabels)

	// Phase 0: resolve --to and the extra --add labels in one repo lookup.
	ids, err := ResolveLabelIDs(owner, repo, append([]string{to}, addRefs...), svc)
	if err != nil {
		return nil, err
	}
	toID, addIDs := ids[0], ids[1:]

	type resolved struct {
		current   []*models.Label
		fromID    int64
		removeIDs []int64
	}
	plan := make([]resolved, len(indexes))

	// Phase 1: resolve — fetch every resource's current labels and resolve
	// --from and the --remove refs against them. No mutation happens here.
	var unknown, missing []string
	seenUnknown := make(map[string]bool)
	for i, index := range indexes {
		current, ferr := fetchLabels(index)
		if ferr != nil {
			return nil, ferr
		}
		plan[i].current = current

		fromID, ferr := ResolveLabelRefFromLabelsOrRepo(owner, repo, from, current, svc)
		switch {
		case ferr != nil:
			unknown = appendUnknown(unknown, seenUnknown, from)
		case !hasLabelID(current, fromID):
			missing = append(missing, fmt.Sprintf("%s %d", noun, index))
		default:
			plan[i].fromID = fromID
		}

		rids, unresolved := resolveRemoveRefs(owner, repo, removeRefs, current, svc)
		plan[i].removeIDs = rids
		for _, ref := range unresolved {
			unknown = appendUnknown(unknown, seenUnknown, ref)
		}
	}
	if len(unknown) > 0 {
		return nil, fmt.Errorf("label(s) not found: %s", strings.Join(unknown, ", "))
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("label %q is not on %s", from, strings.Join(missing, ", "))
	}

	// Phase 2: apply — reached only if every label resolved and every resource
	// carries --from.
	results := make([]LabelOperationResponse, 0, len(indexes))
	for i, index := range indexes {
		drop := append([]int64{plan[i].fromID}, plan[i].removeIDs...)
		add := append([]int64{toID}, addIDs...)
		updated, aerr := svc.ReplaceIssueLabels(owner, repo, index, models.IssueLabelsOption{
			Labels: ToAny(transitionLabelIDs(plan[i].current, drop, add)),
		})
		if aerr != nil {
			return nil, aerr
		}
		results = append(results, LabelOperationResponse{
			Status:  successStatus,
			Action:  "transition",
			Num:     index,
			Labels:  Labels2LabelNames(updated),
			From:    from,
			To:      to,
			Message: transitionMessage(from, to, addRefs, removeRefs),
		})
	}
	return results, nil
}

// transitionLabelIDs builds the replacement label set of one resource: the
// current labels plus add, minus drop, without duplicates and in that order.
// Drop wins over add, so a label in both --add and --remove ends up removed,
// exactly as in the batch path.
func transitionLabelIDs(current []*models.Label, drop, add []int64) []int64 {
	dropped := make(map[int64]bool, len(drop))
	for _, id := range drop {
		dropped[id] = true
	}
	ids := make([]int64, 0, len(current)+len(add))
	seen := make(map[int64]bool, len(current)+len(add))
	for _, l := range current {
		if dropped[l.ID] {
			continue
		}
		seen[l.ID] = true
		ids = append(ids, l.ID)
	}
	for _, id := range add {
		if seen[id] || dropped[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids
}

// transitionMessage states what the call did: the transition itself, plus any
// extra --add/--remove labels it carried.
func transitionMessage(from, to string, added, removed []string) string {
	msg := fmt.Sprintf("Transitioned label from '%s' to '%s'", from, to)
	if len(added) > 0 {
		msg += fmt.Sprintf("; added '%s'", strings.Join(added, "', '"))
	}
	if len(removed) > 0 {
		msg += fmt.Sprintf("; removed '%s'", strings.Join(removed, "', '"))
	}
	return msg
}

// hasLabelID reports whether labels carries the given label ID.
func hasLabelID(labels []*models.Label, id int64) bool {
	return slices.ContainsFunc(labels, func(l *models.Label) bool {
		return l.ID == id
	})
}
