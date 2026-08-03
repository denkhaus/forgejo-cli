package shared

import (
	"strings"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// ActionRunJobListItem is a compact workflow-run job for the
// `actions runs jobs <run-number>` command. The SDK's ActionRunJob is sparse
// (no conclusion/duration/started — see the actions API matrix); these are the
// fields it carries. The job ID + attempt are exactly what `runs logs --job`
// (plan 0001 W3) needs.
type ActionRunJobListItem struct {
	ID      int64  `json:"id"`                // job database id (the jobID for logs)
	Name    string `json:"name"`              // job name
	Status  string `json:"status"`            // success | running | failure | waiting | …
	Attempt int64  `json:"attempt,omitempty"` // attempt number (for logs --job --attempt)
	RunsOn  string `json:"runs_on,omitempty"` // runner labels joined ("ubuntu-latest")
	RunID   int64  `json:"run_id,omitempty"`  // parent workflow run id
	Needs   string `json:"needs,omitempty"`   // dependent job names joined
}

// MapActionRunJobsToListItems converts SDK action run jobs to ActionRunJobListItem slices.
func MapActionRunJobsToListItems(jobs []*models.ActionRunJob) []ActionRunJobListItem {
	items := make([]ActionRunJobListItem, 0, len(jobs))
	for _, job := range jobs {
		if job == nil {
			continue
		}
		items = append(items, MapActionRunJobToListItem(job))
	}
	return items
}

// MapActionRunJobToListItem converts a single SDK action run job to ActionRunJobListItem.
func MapActionRunJobToListItem(job *models.ActionRunJob) ActionRunJobListItem {
	if job == nil {
		return ActionRunJobListItem{}
	}
	return ActionRunJobListItem{
		ID:      job.ID,
		Name:    job.Name,
		Status:  job.Status,
		Attempt: job.Attempt,
		RunsOn:  strings.Join(job.RunsOn, ","),
		RunID:   job.RunID,
		Needs:   strings.Join(job.Needs, ","),
	}
}
