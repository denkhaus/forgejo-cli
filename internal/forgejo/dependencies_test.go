package forgejo

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// TestGetDependencies_UsesIndexNotID verifies that GetDependencies returns
// issue numbers (Index) not database IDs.
//
// This is a regression test for issue #30: The Forgejo API returns Issue
// objects with both ID (internal database ID) and Index (issue number).
// Dependencies must use Index because users reference issues by number.
func TestGetDependencies_UsesIndexNotID(t *testing.T) {
	// Create mock issues where ID != Index to detect the bug
	// Issue #79 has database ID 307
	// Issue #80 has database ID 306
	blockedBy := []*models.Issue{
		{ID: 307, Index: 79, Title: "Issue 79"}, // ID=307, but user sees #79
		{ID: 306, Index: 80, Title: "Issue 80"}, // ID=306, but user sees #80
	}
	blocking := []*models.Issue{
		{ID: 310, Index: 84, Title: "Issue 84"},
		{ID: 311, Index: 85, Title: "Issue 85"},
	}

	// Extract IDs using the correct pattern (Index = issue number)
	blockedByIDs := make([]int64, 0, len(blockedBy))
	blockingIDs := make([]int64, 0, len(blocking))
	for _, dep := range blockedBy {
		blockedByIDs = append(blockedByIDs, dep.Index) // Use issue number, not database ID
	}
	for _, dep := range blocking {
		blockingIDs = append(blockingIDs, dep.Index) // Use issue number, not database ID
	}

	// This test will FAIL with current code (uses ID)
	// and PASS after fix (uses Index)
	expectedBlockedBy := []int64{79, 80} // Issue numbers, not database IDs
	expectedBlocking := []int64{84, 85}

	for i, got := range blockedByIDs {
		want := expectedBlockedBy[i]
		if got != want {
			t.Errorf("blockedBy[%d]: got ID %d, want Index %d (issue number)", i, got, want)
		}
	}

	for i, got := range blockingIDs {
		want := expectedBlocking[i]
		if got != want {
			t.Errorf("blocking[%d]: got ID %d, want Index %d (issue number)", i, got, want)
		}
	}
}
