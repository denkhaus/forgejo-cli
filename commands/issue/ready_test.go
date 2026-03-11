package issue

import (
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestReadyCmd(t *testing.T) {
	t.Run("command definition", func(t *testing.T) {
		cmd := ReadyCmd()
		assert.Equal(t, "ready", cmd.Name)
		assert.Len(t, cmd.Flags, 1) // repo flag
	})
}

// TestCategorizeIssuesByDeps_IgnoresClosedDependencies verifies that only OPEN
// dependencies are considered blocking. Issues with all dependencies CLOSED
// should be categorized as "ready", not "blocked".
//
// This is a regression test for issue #31: The `forgejo issue ready` command
// reported issues as blocked even when their dependencies were closed.
func TestCategorizeIssuesByDeps_IgnoresClosedDependencies(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)

	t.Run("issue with all dependencies closed is ready", func(t *testing.T) {
		// Setup: Issue 81 depends on issues 79 and 80, but both are CLOSED
		issues := []*models.Issue{
			{Index: 81, Title: "Issue 81 - depends on closed issues", State: models.StateType(forgejo_sdk.StateOpen)},
		}

		// ListIssueDependencies returns full Issue objects with state
		mockSvc.EXPECT().
			ListIssueDependencies("owner", "repo", int64(81), gomock.Any()).
			Return([]*models.Issue{
				{Index: 79, Title: "Issue 79", State: models.StateType(forgejo_sdk.StateClosed)},
				{Index: 80, Title: "Issue 80", State: models.StateType(forgejo_sdk.StateClosed)},
			}, nil)

		ready, blocked, err := categorizeIssuesByDeps(mockSvc, "owner", "repo", issues)

		assert.NoError(t, err)
		// Issue 81 should be READY (all deps closed)
		assert.Len(t, ready, 1, "issue 81 should be ready (all deps closed)")
		assert.Equal(t, int64(81), ready[0].Num)
		assert.Empty(t, ready[0].Deps, "deps should be empty since all are closed")

		// Nothing should be blocked
		assert.Len(t, blocked, 0, "nothing should be blocked")
	})

	t.Run("issue with mixed open/closed deps is blocked by open only", func(t *testing.T) {
		// Setup: Issue 82 depends on 79 (closed), 83 (open), and 84 (closed)
		issues := []*models.Issue{
			{Index: 82, Title: "Issue 82 - mixed deps", State: models.StateType(forgejo_sdk.StateOpen)},
		}

		mockSvc.EXPECT().
			ListIssueDependencies("owner", "repo", int64(82), gomock.Any()).
			Return([]*models.Issue{
				{Index: 79, State: models.StateType(forgejo_sdk.StateClosed)},
				{Index: 83, State: models.StateType(forgejo_sdk.StateOpen)}, // OPEN - this blocks
				{Index: 84, State: models.StateType(forgejo_sdk.StateClosed)},
			}, nil)

		ready, blocked, err := categorizeIssuesByDeps(mockSvc, "owner", "repo", issues)

		assert.NoError(t, err)
		// Issue 82 should be BLOCKED by only issue 83 (open)
		assert.Len(t, ready, 0, "nothing should be ready")
		assert.Len(t, blocked, 1, "issue 82 should be blocked")
		assert.Equal(t, int64(82), blocked[0].Num)
		// Only the OPEN dependency should be in the deps array
		assert.Equal(t, []int64{83}, blocked[0].Deps, "only open deps should block")
	})

	t.Run("issue with no dependencies is ready", func(t *testing.T) {
		issues := []*models.Issue{
			{Index: 85, Title: "Issue 85 - no deps", State: models.StateType(forgejo_sdk.StateOpen)},
		}

		mockSvc.EXPECT().
			ListIssueDependencies("owner", "repo", int64(85), gomock.Any()).
			Return([]*models.Issue{}, nil)

		ready, blocked, err := categorizeIssuesByDeps(mockSvc, "owner", "repo", issues)

		assert.NoError(t, err)
		assert.Len(t, ready, 1, "issue with no deps should be ready")
		assert.Len(t, blocked, 0)
	})

	t.Run("issue with all open deps is blocked", func(t *testing.T) {
		issues := []*models.Issue{
			{Index: 86, Title: "Issue 86 - blocked by open", State: models.StateType(forgejo_sdk.StateOpen)},
		}

		mockSvc.EXPECT().
			ListIssueDependencies("owner", "repo", int64(86), gomock.Any()).
			Return([]*models.Issue{
				{Index: 87, State: models.StateType(forgejo_sdk.StateOpen)},
				{Index: 88, State: models.StateType(forgejo_sdk.StateOpen)},
			}, nil)

		ready, blocked, err := categorizeIssuesByDeps(mockSvc, "owner", "repo", issues)

		assert.NoError(t, err)
		assert.Len(t, ready, 0, "issue should not be ready")
		assert.Len(t, blocked, 1, "issue should be blocked")
		assert.Equal(t, []int64{87, 88}, blocked[0].Deps, "all open deps should block")
	})

	t.Run("API error handling - treated as blocked", func(t *testing.T) {
		// When we can't get dependencies, the issue is treated as potentially blocked
		// This matches the original behavior for safety
		issues := []*models.Issue{
			{Index: 89, Title: "Issue 89", State: models.StateType(forgejo_sdk.StateOpen)},
		}

		mockSvc.EXPECT().
			ListIssueDependencies("owner", "repo", int64(89), gomock.Any()).
			Return(nil, assert.AnError)

		ready, blocked, err := categorizeIssuesByDeps(mockSvc, "owner", "repo", issues)

		// No error is returned - issue is just marked as blocked
		assert.NoError(t, err)
		assert.Len(t, ready, 0)
		assert.Len(t, blocked, 1, "API error causes issue to be marked as blocked")
		assert.Equal(t, int64(89), blocked[0].Num)
		assert.Nil(t, blocked[0].Deps, "deps unknown due to API error")
	})
}
