package shared

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/assert"
)

func TestMapActionRunnerToListItem(t *testing.T) {
	r := &models.ActionRunner{
		ID:      42,
		Name:    "ci-runner",
		Status:  "active",
		Labels:  []string{"ubuntu", "docker"},
		Version: "v5.0.0",
	}
	item := MapActionRunnerToListItem(r)
	assert.Equal(t, int64(42), item.ID)
	assert.Equal(t, "ci-runner", item.Name)
	assert.Equal(t, "active", item.Status)
	assert.Equal(t, []string{"ubuntu", "docker"}, item.Labels)
	assert.Equal(t, "v5.0.0", item.Version)
}

func TestMapActionRunnerToListItem_Nil(t *testing.T) {
	assert.Equal(t, ActionRunnerListItem{}, MapActionRunnerToListItem(nil))
}

func TestMapActionRunnerToView(t *testing.T) {
	r := &models.ActionRunner{
		ID:          7,
		Name:        "rel",
		Status:      "idle",
		Labels:      []string{"linux"},
		Version:     "v5.0.1",
		Description: "release runner",
		UUID:        "abc-uuid",
		Ephemeral:   true,
	}
	v := MapActionRunnerToView(r)
	assert.Equal(t, int64(7), v.ID)
	assert.Equal(t, "rel", v.Name)
	assert.Equal(t, "idle", v.Status)
	assert.Equal(t, []string{"linux"}, v.Labels)
	assert.Equal(t, "release runner", v.Description)
	assert.Equal(t, "abc-uuid", v.UUID)
	assert.True(t, v.Ephemeral)
}

func TestMapActionRunnersToListItems_SkipsNil(t *testing.T) {
	items := MapActionRunnersToListItems([]*models.ActionRunner{{ID: 1}, nil, {ID: 2}})
	assert.Len(t, items, 2)
	assert.Equal(t, int64(1), items[0].ID)
	assert.Equal(t, int64(2), items[1].ID)
}
