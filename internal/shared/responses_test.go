package shared

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/assert"
)

func TestMapIssuesToListItems_NilReturnsEmptySlice(t *testing.T) {
	result := MapIssuesToListItems(nil)
	assert.NotNil(t, result, "Should return non-nil slice")
	assert.Empty(t, result, "Should return empty slice, not nil")
}

func TestMapIssuesToListItems_EmptyReturnsEmpty(t *testing.T) {
	result := MapIssuesToListItems([]*models.Issue{})
	assert.NotNil(t, result)
	assert.Empty(t, result)
}

func TestMapPullRequestsToListItems_NilReturnsEmptySlice(t *testing.T) {
	result := MapPullRequestsToListItems(nil)
	assert.NotNil(t, result, "Should return non-nil slice")
	assert.Empty(t, result, "Should return empty slice, not nil")
}

func TestMapPullRequestsToListItems_EmptyReturnsEmpty(t *testing.T) {
	result := MapPullRequestsToListItems([]*models.PullRequest{})
	assert.NotNil(t, result)
	assert.Empty(t, result)
}

func TestMapComments_NilReturnsEmptySlice(t *testing.T) {
	result := MapComments(nil)
	assert.NotNil(t, result, "Should return non-nil slice")
	assert.Empty(t, result, "Should return empty slice, not nil")
}

func TestMapComments_EmptyReturnsEmpty(t *testing.T) {
	result := MapComments([]*models.Comment{})
	assert.NotNil(t, result)
	assert.Empty(t, result)
}
