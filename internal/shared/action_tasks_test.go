package shared

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/assert"
)

func TestMapActionTaskToListItem(t *testing.T) {
	task := &models.ActionTask{
		ID:           7,
		Name:         "build",
		DisplayTitle: "Build job",
		Status:       "success",
		RunNumber:    12,
		WorkflowID:   "ci.yml",
		Event:        "push",
		HeadBranch:   "main",
		HeadSHA:      "abc123",
		URL:          "http://example/tasks/7",
	}
	item := MapActionTaskToListItem(task)
	assert.Equal(t, int64(7), item.ID)
	assert.Equal(t, "build", item.Name)
	assert.Equal(t, "Build job", item.Title)
	assert.Equal(t, "success", item.Status)
	assert.Equal(t, int64(12), item.Run)
	assert.Equal(t, "ci.yml", item.Workflow)
	assert.Equal(t, "push", item.Event)
	assert.Equal(t, "main", item.Ref)
	assert.Equal(t, "abc123", item.Commit)
	assert.Equal(t, "http://example/tasks/7", item.URL)
}

func TestMapActionTaskToListItem_Nil(t *testing.T) {
	assert.Equal(t, ActionTaskListItem{}, MapActionTaskToListItem(nil))
}

func TestMapActionTasksToListItems_SkipsNil(t *testing.T) {
	items := MapActionTasksToListItems([]*models.ActionTask{{ID: 1}, nil, {ID: 2}})
	assert.Len(t, items, 2)
	assert.Equal(t, int64(1), items[0].ID)
	assert.Equal(t, int64(2), items[1].ID)
}
