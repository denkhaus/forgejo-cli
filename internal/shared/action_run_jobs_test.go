package shared

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/assert"
)

func TestMapActionRunJobToListItem(t *testing.T) {
	job := &models.ActionRunJob{
		ID: 7, Name: "build", Status: "success", Attempt: 2,
		RunsOn: []string{"ubuntu-latest", "go"}, RunID: 99, Needs: []string{"setup"},
	}
	item := MapActionRunJobToListItem(job)
	assert.Equal(t, int64(7), item.ID)
	assert.Equal(t, "build", item.Name)
	assert.Equal(t, "success", item.Status)
	assert.Equal(t, int64(2), item.Attempt)
	assert.Equal(t, "ubuntu-latest,go", item.RunsOn) // labels joined
	assert.Equal(t, int64(99), item.RunID)
	assert.Equal(t, "setup", item.Needs)
}

func TestMapActionRunJobToListItem_Nil(t *testing.T) {
	assert.Equal(t, ActionRunJobListItem{}, MapActionRunJobToListItem(nil))
}
