package shared

import (
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// ActionTaskListItem is a compact action task for the `actions tasks list` command.
// Mirrors ActionRunListItem. Action tasks are runner-internal execution units
// (one per job-step on a runner); useful for debugging failed/blocked runs (#55).
// Field selection for table output lives in internal/output.
type ActionTaskListItem struct {
	ID       int64  `json:"id"`                 // task database id
	Name     string `json:"name"`               // task name
	Title    string `json:"title,omitempty"`    // display_title
	Status   string `json:"status"`             // success | running | failure | blocked | …
	Run      int64  `json:"run"`                // run_number this task belongs to
	Workflow string `json:"workflow,omitempty"` // workflow_id
	Event    string `json:"event,omitempty"`    // trigger event
	Ref      string `json:"ref,omitempty"`      // head_branch
	Commit   string `json:"commit,omitempty"`   // head_sha
	Started  string `json:"started,omitempty"`  // run_started_at
	Created  string `json:"created,omitempty"`  // created_at
	Updated  string `json:"updated,omitempty"`  // updated_at
	URL      string `json:"url,omitempty"`      // task web url
}

// MapActionTasksToListItems converts SDK action tasks to ActionTaskListItem slices.
func MapActionTasksToListItems(tasks []*models.ActionTask) []ActionTaskListItem {
	items := make([]ActionTaskListItem, 0, len(tasks))
	for _, task := range tasks {
		if task == nil {
			continue
		}
		items = append(items, MapActionTaskToListItem(task))
	}
	return items
}

// MapActionTaskToListItem converts a single SDK action task to ActionTaskListItem.
func MapActionTaskToListItem(task *models.ActionTask) ActionTaskListItem {
	if task == nil {
		return ActionTaskListItem{}
	}
	item := ActionTaskListItem{
		ID:       task.ID,
		Name:     task.Name,
		Title:    task.DisplayTitle,
		Status:   task.Status,
		Run:      task.RunNumber,
		Workflow: task.WorkflowID,
		Event:    task.Event,
		Ref:      task.HeadBranch,
		Commit:   task.HeadSHA,
		URL:      task.URL,
	}
	if !task.RunStartedAt.IsZero() {
		item.Started = task.RunStartedAt.String()
	}
	if !task.CreatedAt.IsZero() {
		item.Created = task.CreatedAt.String()
	}
	if !task.UpdatedAt.IsZero() {
		item.Updated = task.UpdatedAt.String()
	}
	return item
}
