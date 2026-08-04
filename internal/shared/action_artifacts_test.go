package shared

import (
	"testing"
	"time"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	strfmt "github.com/go-openapi/strfmt"
	"github.com/stretchr/testify/assert"
)

func TestMapActionArtifactToListItem(t *testing.T) {
	created := strfmt.DateTime(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	a := &models.ActionArtifact{
		ID: 42, Name: "build-output", SizeInBytes: 1024, RunID: 7,
		Expired: true, ArchiveDownloadURL: "https://ex/a.zip",
		CreatedAt: created, UpdatedAt: created,
	}
	item := MapActionArtifactToListItem(a)
	assert.Equal(t, int64(42), item.ID)
	assert.Equal(t, "build-output", item.Name)
	assert.Equal(t, int64(1024), item.SizeInBytes)
	assert.Equal(t, int64(7), item.RunID)
	assert.True(t, item.Expired)
	assert.Equal(t, "https://ex/a.zip", item.ArchiveDownloadURL)
	assert.Equal(t, created.String(), item.CreatedAt)
	assert.Equal(t, created.String(), item.UpdatedAt)
	assert.Empty(t, item.ExpiresAt) // not set → omitted
}

func TestMapActionArtifactToListItem_Nil(t *testing.T) {
	assert.Equal(t, ActionArtifactListItem{}, MapActionArtifactToListItem(nil))
}

func TestMapActionArtifactsToListItems_SkipsNil(t *testing.T) {
	in := []*models.ActionArtifact{{ID: 1}, nil, {ID: 2}}
	items := MapActionArtifactsToListItems(in)
	assert.Len(t, items, 2)
	assert.Equal(t, int64(1), items[0].ID)
	assert.Equal(t, int64(2), items[1].ID)
}
