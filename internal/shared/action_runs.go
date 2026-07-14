package shared

import (
	"time"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// ActionRunListItem is a compact workflow run for the `actions runs list` command.
// Mirrors IssueListItem. Field selection for table output lives in
// internal/output (ActionRunFieldNames).
type ActionRunListItem struct {
	Num      int64  `json:"num"`      // run number (index_in_repo)
	Title    string `json:"title"`
	Workflow string `json:"workflow"` // workflow file
	Event    string `json:"event"`
	Ref      string `json:"ref"`      // pretty ref (branch/tag)
	Status   string `json:"status"`
	Duration string `json:"duration,omitempty"`
	Trigger  string `json:"trigger,omitempty"` // trigger user
	When     string `json:"when,omitempty"`    // started
	Commit   string `json:"commit,omitempty"`  // head commit sha
	URL      string `json:"url,omitempty"`
}

// ActionRunViewResponse is the detail view for `actions runs view <id>`.
// NOTE: per-job detail is deferred — the /actions/runs/{id}/jobs route is absent
// on Forgejo 15.0.3 (see #51); when it exists, add a Jobs []ActionRunJobListItem.
type ActionRunViewResponse struct {
	Num      int64  `json:"num"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Event    string `json:"event"`
	Workflow string `json:"workflow"`
	Ref      string `json:"ref"`
	Commit   string `json:"commit,omitempty"`
	Trigger  string `json:"trigger,omitempty"`
	Duration string `json:"duration,omitempty"`
	Started  string `json:"started,omitempty"`
	Stopped  string `json:"stopped,omitempty"`
	Created  string `json:"created,omitempty"`
	URL      string `json:"url,omitempty"`
}

// MapActionRunsToListItems converts SDK action runs to ActionRunListItem slices.
func MapActionRunsToListItems(runs []*models.ActionRun) []ActionRunListItem {
	items := make([]ActionRunListItem, 0, len(runs))
	for _, run := range runs {
		if run == nil {
			continue
		}
		items = append(items, MapActionRunToListItem(run))
	}
	return items
}

// MapActionRunToListItem converts a single SDK action run to ActionRunListItem.
func MapActionRunToListItem(run *models.ActionRun) ActionRunListItem {
	if run == nil {
		return ActionRunListItem{}
	}
	item := ActionRunListItem{
		Num:      run.Index,
		Title:    run.Title,
		Workflow: run.WorkflowID,
		Event:    run.Event,
		Ref:      run.PrettyRef,
		Status:   run.Status,
		Commit:   run.CommitSHA,
		URL:      run.HTMLURL,
	}
	if run.Duration != 0 {
		item.Duration = time.Duration(run.Duration).String()
	}
	if !run.Started.IsZero() {
		item.When = run.Started.String()
	}
	if run.TriggerUser != nil {
		item.Trigger = run.TriggerUser.UserName
	}
	return item
}

// MapActionRunToView converts a single SDK action run to a detail view.
func MapActionRunToView(run *models.ActionRun) ActionRunViewResponse {
	if run == nil {
		return ActionRunViewResponse{}
	}
	v := ActionRunViewResponse{
		Num:      run.Index,
		Title:    run.Title,
		Status:   run.Status,
		Event:    run.Event,
		Workflow: run.WorkflowID,
		Ref:      run.PrettyRef,
		Commit:   run.CommitSHA,
		URL:      run.HTMLURL,
	}
	if run.Duration != 0 {
		v.Duration = time.Duration(run.Duration).String()
	}
	if !run.Started.IsZero() {
		v.Started = run.Started.String()
	}
	if !run.Stopped.IsZero() {
		v.Stopped = run.Stopped.String()
	}
	if !run.Created.IsZero() {
		v.Created = run.Created.String()
	}
	if run.TriggerUser != nil {
		v.Trigger = run.TriggerUser.UserName
	}
	return v
}
