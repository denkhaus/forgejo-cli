package shared

import (
	"fmt"
	"time"

	forgejo_sdk "github.com/denkhaus/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
)

// ActionRunListItem is a compact workflow run for the `actions runs list` command.
// Mirrors IssueListItem. Field selection for table output lives in
// internal/output (ActionRunFieldNames).
type ActionRunListItem struct {
	Num      int64  `json:"num"` // run number (index_in_repo)
	Title    string `json:"title"`
	Workflow string `json:"workflow"` // workflow file
	Event    string `json:"event"`
	Ref      string `json:"ref"` // pretty ref (branch/tag)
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

// ActionRunJobStepItem is one step of a workflow job (`actions job view`).
// Number is the value the job-logs endpoint's ?step= filter accepts; 0 is the
// "Set up job" head entry, the last index is "Complete job".
type ActionRunJobStepItem struct {
	Number  int64  `json:"number"`
	Name    string `json:"name"`
	Status  string `json:"status,omitempty"`
	Started string `json:"started,omitempty"`
	Stopped string `json:"stopped,omitempty"`
}

// ActionRunJobViewResponse is the detail view for `actions job view <job-id>`.
type ActionRunJobViewResponse struct {
	ID      int64                  `json:"id"`
	Name    string                 `json:"name"`
	Status  string                 `json:"status"`
	RunID   int64                  `json:"run_id,omitempty"`
	Attempt int64                  `json:"attempt,omitempty"`
	URL     string                 `json:"url,omitempty"`
	Steps   []ActionRunJobStepItem `json:"steps,omitempty"`
}

// MapActionRunJobToView converts a single SDK action run job to its detail
// view, including the step list (SDK-17.0.2).
func MapActionRunJobToView(job *models.ActionRunJob) ActionRunJobViewResponse {
	if job == nil {
		return ActionRunJobViewResponse{}
	}
	v := ActionRunJobViewResponse{
		ID:      job.ID,
		Name:    job.Name,
		Status:  job.Status,
		RunID:   job.RunID,
		Attempt: job.Attempt,
		URL:     job.HTMLURL,
	}
	for _, s := range job.Steps {
		if s == nil {
			continue
		}
		item := ActionRunJobStepItem{
			Number: s.Number,
			Name:   s.Name,
			Status: s.Status,
		}
		if !s.Started.IsZero() {
			item.Started = s.Started.String()
		}
		if !s.Stopped.IsZero() {
			item.Stopped = s.Stopped.String()
		}
		v.Steps = append(v.Steps, item)
	}
	return v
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

// ResolveRunID resolves a user-visible run-number (ActionRun.Index, repo-unique,
// the "#" shown by `actions runs list`) to the run's internal database id, which
// the run-scoped API routes (cancel/delete/logs/...) require. It lists runs
// filtered by run-number and returns the first match's id.
//
// The run-number -> id split is documented in the actions API matrix; see #76
// and plan 0001 (cross-cutting concern #1).
func ResolveRunID(svc ForgejoService, owner, repo string, runNumber int64) (int64, error) {
	// Page 1, PageSize 5 — run-number is repo-unique, so a single match is
	// expected; a small page keeps the lookup cheap.
	runs, err := svc.ListActionRuns(owner, repo, forgejo_sdk.ListActionRunsOption{
		ListOptions: forgejo_sdk.ListOptions{Page: 1, PageSize: 5},
		RunNumber:   runNumber,
	})
	if err != nil {
		return 0, err
	}
	if len(runs) == 0 {
		return 0, fmt.Errorf("no workflow run with run-number %d", runNumber)
	}
	return runs[0].ID, nil
}
