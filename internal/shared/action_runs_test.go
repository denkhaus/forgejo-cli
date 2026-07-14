package shared

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/assert"
)

func TestMapActionRunToListItem(t *testing.T) {
	run := &models.ActionRun{
		ID:          7, // internal id (must NOT become Num)
		Index:       12,
		Title:       "CI",
		Status:      "success",
		Event:       "push",
		WorkflowID:  "ci.yml",
		PrettyRef:   "main",
		CommitSHA:   "abc123",
		HTMLURL:     "http://example/runs/12",
		Duration:    83_000_000_000, // 1m23s
		TriggerUser: &models.User{UserName: "denkhaus"},
	}
	item := MapActionRunToListItem(run)
	assert.Equal(t, int64(12), item.Num) // Index (run number), not ID
	assert.Equal(t, "CI", item.Title)
	assert.Equal(t, "success", item.Status)
	assert.Equal(t, "ci.yml", item.Workflow)
	assert.Equal(t, "push", item.Event)
	assert.Equal(t, "main", item.Ref)
	assert.Equal(t, "abc123", item.Commit)
	assert.Equal(t, "http://example/runs/12", item.URL)
	assert.Equal(t, "1m23s", item.Duration)
	assert.Equal(t, "denkhaus", item.Trigger)
}

func TestMapActionRunToListItem_Nil(t *testing.T) {
	assert.Equal(t, ActionRunListItem{}, MapActionRunToListItem(nil))
}

func TestMapActionRunToView(t *testing.T) {
	run := &models.ActionRun{
		Index:      5,
		Title:      "Rel",
		Status:     "failure",
		WorkflowID: "release.yml",
		PrettyRef:  "v1",
		Duration:   47_000_000_000, // 47s
	}
	v := MapActionRunToView(run)
	assert.Equal(t, int64(5), v.Num)
	assert.Equal(t, "failure", v.Status)
	assert.Equal(t, "release.yml", v.Workflow)
	assert.Equal(t, "v1", v.Ref)
	assert.Equal(t, "47s", v.Duration)
}

func TestMapActionRunsToListItems_SkipsNil(t *testing.T) {
	items := MapActionRunsToListItems([]*models.ActionRun{{Index: 1}, nil, {Index: 2}})
	assert.Len(t, items, 2)
	assert.Equal(t, int64(1), items[0].Num)
	assert.Equal(t, int64(2), items[1].Num)
}
