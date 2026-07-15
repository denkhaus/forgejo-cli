package shared

import (
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// ActionRunnerListItem is a compact runner for the `actions runners list` command.
// Mirrors ActionRunListItem. Field selection for table output lives in
// internal/output (action_runners.go). Default fields per decision #46:
// id, name, status, labels, version.
type ActionRunnerListItem struct {
	ID      int64    `json:"id"`
	Name    string   `json:"name"`
	Status  string   `json:"status"`
	Labels  []string `json:"labels,omitempty"`
	Version string   `json:"version,omitempty"`
}

// ActionRunnerViewResponse is the detail view for `actions runners view <id>`.
type ActionRunnerViewResponse struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Status      string   `json:"status"`
	Labels      []string `json:"labels,omitempty"`
	Version     string   `json:"version,omitempty"`
	Description string   `json:"description,omitempty"`
	UUID        string   `json:"uuid,omitempty"`
	Ephemeral   bool     `json:"ephemeral,omitempty"`
}

// MapActionRunnersToListItems converts SDK runners to ActionRunnerListItem slices.
func MapActionRunnersToListItems(runners []*models.ActionRunner) []ActionRunnerListItem {
	items := make([]ActionRunnerListItem, 0, len(runners))
	for _, r := range runners {
		if r == nil {
			continue
		}
		items = append(items, MapActionRunnerToListItem(r))
	}
	return items
}

// MapActionRunnerToListItem converts a single SDK runner to ActionRunnerListItem.
func MapActionRunnerToListItem(r *models.ActionRunner) ActionRunnerListItem {
	if r == nil {
		return ActionRunnerListItem{}
	}
	return ActionRunnerListItem{
		ID:      r.ID,
		Name:    r.Name,
		Status:  r.Status,
		Labels:  r.Labels,
		Version: r.Version,
	}
}

// MapActionRunnerToView converts a single SDK runner to a detail view.
func MapActionRunnerToView(r *models.ActionRunner) ActionRunnerViewResponse {
	if r == nil {
		return ActionRunnerViewResponse{}
	}
	return ActionRunnerViewResponse{
		ID:          r.ID,
		Name:        r.Name,
		Status:      r.Status,
		Labels:      r.Labels,
		Version:     r.Version,
		Description: r.Description,
		UUID:        r.UUID,
		Ephemeral:   r.Ephemeral,
	}
}
