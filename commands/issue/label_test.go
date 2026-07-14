package issue

import (
	"testing"
	"time"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestParseIndexes(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		expected    []int64
		expectError bool
	}{
		{
			name:     "single issue number",
			args:     []string{"42"},
			expected: []int64{42},
		},
		{
			name:     "multiple issue numbers",
			args:     []string{"1", "2", "3"},
			expected: []int64{1, 2, 3},
		},
		{
			name:        "comma-separated not supported (args are pre-split)",
			args:        []string{"1,2,3"},
			expected:    nil,
			expectError: true,
		},
		{
			name:        "invalid issue number",
			args:        []string{"abc"},
			expected:    nil,
			expectError: true,
		},
		{
			name:        "empty args",
			args:        []string{},
			expected:    []int64{},
			expectError: false,
		},
		{
			name:     "large issue number",
			args:     []string{"9223372036854775807"}, // Max int64
			expected: []int64{9223372036854775807},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseIndexes(tt.args)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestFilterLabel(t *testing.T) {
	labels := []*models.Label{
		{ID: 1, Name: "bug"},
		{ID: 2, Name: "enhancement"},
		{ID: 3, Name: "ready-to-merge"},
	}

	t.Run("filters out label by name", func(t *testing.T) {
		result := filterLabel(labels, "bug")

		assert.Equal(t, []string{"enhancement", "ready-to-merge"}, result)
	})

	t.Run("case insensitive filtering", func(t *testing.T) {
		result := filterLabel(labels, "BUG")

		assert.Equal(t, []string{"enhancement", "ready-to-merge"}, result)
	})

	t.Run("non-existent label returns all", func(t *testing.T) {
		result := filterLabel(labels, "nonexistent")

		assert.Equal(t, []string{"bug", "enhancement", "ready-to-merge"}, result)
	})

	t.Run("empty label list", func(t *testing.T) {
		result := filterLabel([]*models.Label{}, "bug")

		assert.Empty(t, result)
	})
}

func TestFilterLabelByName(t *testing.T) {
	labels := []string{"bug", "enhancement", "ready-to-merge"}

	t.Run("filters out label by name", func(t *testing.T) {
		result := filterLabelByName(labels, "bug")

		assert.Equal(t, []string{"enhancement", "ready-to-merge"}, result)
	})

	t.Run("case insensitive filtering", func(t *testing.T) {
		result := filterLabelByName(labels, "ENHANCEMENT")

		assert.Equal(t, []string{"bug", "ready-to-merge"}, result)
	})

	t.Run("non-existent label returns all", func(t *testing.T) {
		result := filterLabelByName(labels, "nonexistent")

		assert.Equal(t, []string{"bug", "enhancement", "ready-to-merge"}, result)
	})

	t.Run("empty label list", func(t *testing.T) {
		result := filterLabelByName([]string{}, "bug")

		assert.Empty(t, result)
	})
}

func TestContainsLabel(t *testing.T) {
	labels := []string{"bug", "enhancement", "ready-to-merge"}

	t.Run("finds existing label", func(t *testing.T) {
		result := containsLabel(labels, "bug")
		assert.True(t, result)
	})

	t.Run("case insensitive search", func(t *testing.T) {
		result := containsLabel(labels, "BUG")
		assert.True(t, result)
	})

	t.Run("non-existent label returns false", func(t *testing.T) {
		result := containsLabel(labels, "nonexistent")
		assert.False(t, result)
	})

	t.Run("empty label list", func(t *testing.T) {
		result := containsLabel([]string{}, "bug")
		assert.False(t, result)
	})
}

func TestResolveLabelID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)

	t.Run("resolves numeric ID directly", func(t *testing.T) {
		id, err := resolveLabelID("owner", "repo", "123", mockSvc)

		assert.NoError(t, err)
		assert.Equal(t, int64(123), id)
	})

	t.Run("resolves label name via shared function", func(t *testing.T) {
		expectedLabels := []*models.Label{
			{ID: 456, Name: "bug"},
		}

		mockSvc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return(expectedLabels, nil)

		id, err := resolveLabelID("owner", "repo", "bug", mockSvc)

		assert.NoError(t, err)
		assert.Equal(t, int64(456), id)
	})

	t.Run("returns error for invalid numeric value", func(t *testing.T) {
		// This should try to resolve by name instead
		expectedLabels := []*models.Label{}

		mockSvc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return(expectedLabels, nil)

		_, err := resolveLabelID("owner", "repo", "notanumber", mockSvc)

		assert.Error(t, err)
	})
}

func TestPerformSetLabels(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := mocks.NewMockOutputService(ctrl)

	t.Run("sets labels on single issue", func(t *testing.T) {
		expectedLabels := []*models.Label{
			{ID: 1, Name: "bug"},
			{ID: 2, Name: "enhancement"},
		}

		mockSvc.EXPECT().
			ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			Return(expectedLabels, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			Return(nil)

		labels := []string{"bug", "enhancement"}
		err := performSetLabels(nil, []int64{42}, "owner", "repo", labels, mockSvc, mockOutput)

		assert.NoError(t, err)
	})

	t.Run("sets labels on multiple issues", func(t *testing.T) {
		expectedLabels := []*models.Label{
			{ID: 1, Name: "bug"},
		}

		mockSvc.EXPECT().
			ReplaceIssueLabels("owner", "repo", int64(1), gomock.Any()).
			Return(expectedLabels, nil)

		mockSvc.EXPECT().
			ReplaceIssueLabels("owner", "repo", int64(2), gomock.Any()).
			Return(expectedLabels, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			Return(nil)

		labels := []string{"bug"}
		err := performSetLabels(nil, []int64{1, 2}, "owner", "repo", labels, mockSvc, mockOutput)

		assert.NoError(t, err)
	})

	t.Run("handles API error", func(t *testing.T) {
		mockSvc.EXPECT().
			ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			Return(nil, assert.AnError)

		mockOutput.EXPECT().
			PrintError(assert.AnError).
			Return(nil)

		labels := []string{"bug"}
		err := performSetLabels(nil, []int64{42}, "owner", "repo", labels, mockSvc, mockOutput)

		// Function returns error on failure
		assert.Error(t, err)
	})
}

func TestPerformAtomicTransition(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := mocks.NewMockOutputService(ctrl)

	t.Run("transitions from in-review to ready-to-merge", func(t *testing.T) {
		currentLabels := []*models.Label{
			{ID: 1, Name: "in-review"},
			{ID: 2, Name: "bug"},
		}

		newLabels := []*models.Label{
			{ID: 2, Name: "bug"},
			{ID: 3, Name: "ready-to-merge"},
		}

		mockSvc.EXPECT().
			GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: currentLabels}, nil)

		mockSvc.EXPECT().
			ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			Return(newLabels, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			Return(nil)

		err := performAtomicTransition(nil, []int64{42}, "owner", "repo", "in-review", "ready-to-merge", mockSvc, mockOutput)

		assert.NoError(t, err)
	})

	t.Run("handles non-existent from label (adds to label)", func(t *testing.T) {
		currentLabels := []*models.Label{
			{ID: 1, Name: "bug"},
		}

		newLabels := []*models.Label{
			{ID: 1, Name: "bug"},
			{ID: 2, Name: "ready-to-merge"},
		}

		mockSvc.EXPECT().
			GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: currentLabels}, nil)

		mockSvc.EXPECT().
			ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			Return(newLabels, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			Return(nil)

		err := performAtomicTransition(nil, []int64{42}, "owner", "repo", "nonexistent", "ready-to-merge", mockSvc, mockOutput)

		assert.NoError(t, err)
	})

	t.Run("handles GetIssue error", func(t *testing.T) {
		mockSvc.EXPECT().
			GetIssue("owner", "repo", int64(42)).
			Return(nil, assert.AnError)

		mockOutput.EXPECT().
			PrintError(assert.AnError).
			Return(nil)

		err := performAtomicTransition(nil, []int64{42}, "owner", "repo", "in-review", "ready-to-merge", mockSvc, mockOutput)

		assert.Error(t, err)
	})
}

func TestPerformBatchLabels(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := mocks.NewMockOutputService(ctrl)

	t.Run("adds labels", func(t *testing.T) {
		currentLabels := []*models.Label{
			{ID: 1, Name: "bug"},
		}

		updatedLabels := []*models.Label{
			{ID: 1, Name: "bug"},
			{ID: 2, Name: "enhancement"},
		}

		mockSvc.EXPECT().
			GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: currentLabels}, nil)

		mockSvc.EXPECT().
			AddIssueLabels("owner", "repo", int64(42), gomock.Any()).
			Return(updatedLabels, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			Return(nil)

		err := performBatchLabels(nil, []int64{42}, "owner", "repo", "enhancement", "", mockSvc, mockOutput)

		assert.NoError(t, err)
	})

	t.Run("removes labels", func(t *testing.T) {
		currentLabels := []*models.Label{
			{ID: 1, Name: "bug"},
			{ID: 2, Name: "wontfix"},
		}

		mockSvc.EXPECT().
			GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: currentLabels}, nil)

		// Label ID is now resolved from issue's current labels (no ListRepoLabels call needed)
		mockSvc.EXPECT().
			RemoveIssueLabel("owner", "repo", int64(42), int64(2)).
			Return(nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			Return(nil)

		err := performBatchLabels(nil, []int64{42}, "owner", "repo", "", "wontfix", mockSvc, mockOutput)

		assert.NoError(t, err)
	})

	t.Run("batch add and remove", func(t *testing.T) {
		currentLabels := []*models.Label{
			{ID: 1, Name: "bug"},
			{ID: 2, Name: "wontfix"},
		}

		afterAddLabels := []*models.Label{
			{ID: 1, Name: "bug"},
			{ID: 2, Name: "wontfix"},
			{ID: 3, Name: "enhancement"},
		}

		mockSvc.EXPECT().
			GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: currentLabels}, nil)

		mockSvc.EXPECT().
			AddIssueLabels("owner", "repo", int64(42), gomock.Any()).
			Return(afterAddLabels, nil)

		// Label ID is now resolved from issue's current labels (no ListRepoLabels call needed)
		mockSvc.EXPECT().
			RemoveIssueLabel("owner", "repo", int64(42), int64(2)).
			Return(nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			Return(nil)

		err := performBatchLabels(nil, []int64{42}, "owner", "repo", "enhancement", "wontfix", mockSvc, mockOutput)

		assert.NoError(t, err)
	})

	t.Run("prevents duplicate label addition", func(t *testing.T) {
		currentLabels := []*models.Label{
			{ID: 1, Name: "bug"},
		}

		mockSvc.EXPECT().
			GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: currentLabels}, nil)

		mockSvc.EXPECT().
			AddIssueLabels("owner", "repo", int64(42), gomock.Any()).
			Return(currentLabels, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			Return(nil)

		err := performBatchLabels(nil, []int64{42}, "owner", "repo", "bug", "", mockSvc, mockOutput)

		assert.NoError(t, err)
	})
}

// Test LabelCmd structure
func TestLabelCmd(t *testing.T) {
	cmd := LabelCmd()

	assert.Equal(t, "label", cmd.Name)
	assert.Equal(t, "Manage labels on an issue", cmd.Usage)
	assert.Equal(t, []string{"labels"}, cmd.Aliases)

	// Verify flags
	flags := cmd.Flags
	assert.GreaterOrEqual(t, len(flags), 5) // repo, add, remove, set, from, to
}

// Edge case tests
func TestLabelEdgeCases(t *testing.T) {
	t.Run("parseIndexes handles negative numbers", func(t *testing.T) {
		_, err := parseIndexes([]string{"-1"})
		assert.NoError(t, err)
	})

	t.Run("parseIndexes handles zero", func(t *testing.T) {
		result, err := parseIndexes([]string{"0"})

		assert.NoError(t, err)
		assert.Equal(t, []int64{0}, result)
	})

	t.Run("filterLabel handles nil slice", func(t *testing.T) {
		result := filterLabel(nil, "bug")
		assert.Empty(t, result)
	})

	t.Run("filterLabelByName handles nil slice", func(t *testing.T) {
		result := filterLabelByName(nil, "bug")
		assert.Empty(t, result)
	})

	t.Run("containsLabel with mixed case labels", func(t *testing.T) {
		labels := []string{"Bug", "Enhancement", "Ready-to-Merge"}

		assert.True(t, containsLabel(labels, "bug"))
		assert.True(t, containsLabel(labels, "ENHANCEMENT"))
		assert.True(t, containsLabel(labels, "ready-to-merge"))
	})
}

// Test error propagation
func TestLabelErrorPropagation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := mocks.NewMockOutputService(ctrl)

	t.Run("performSetLabels propagates ReplaceIssueLabels error", func(t *testing.T) {
		mockSvc.EXPECT().
			ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			Return(nil, assert.AnError)

		mockOutput.EXPECT().
			PrintError(assert.AnError).
			Return(nil)

		err := performSetLabels(nil, []int64{42}, "owner", "repo", []string{"bug"}, mockSvc, mockOutput)

		assert.Error(t, err)
	})

	t.Run("performAtomicTransition propagates GetIssue error", func(t *testing.T) {
		mockSvc.EXPECT().
			GetIssue("owner", "repo", int64(42)).
			Return(nil, assert.AnError)

		mockOutput.EXPECT().
			PrintError(assert.AnError).
			Return(nil)

		err := performAtomicTransition(nil, []int64{42}, "owner", "repo", "a", "b", mockSvc, mockOutput)

		assert.Error(t, err)
	})

	t.Run("performBatchLabels propagates GetIssue error", func(t *testing.T) {
		mockSvc.EXPECT().
			GetIssue("owner", "repo", int64(42)).
			Return(nil, assert.AnError)

		mockOutput.EXPECT().
			PrintError(assert.AnError).
			Return(nil)

		err := performBatchLabels(nil, []int64{42}, "owner", "repo", "bug", "", mockSvc, mockOutput)

		assert.Error(t, err)
	})
}

// Test label name resolution edge cases
func TestLabelResolutionEdgeCases(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockSvc := mocks.NewMockForgejoService(ctrl)

	t.Run("resolveLabelID with very large number", func(t *testing.T) {
		id, err := resolveLabelID("owner", "repo", "9223372036854775807", mockSvc)

		assert.NoError(t, err)
		assert.Equal(t, int64(9223372036854775807), id)
	})

	t.Run("resolveLabelID with negative number (parsed as ID)", func(t *testing.T) {
		// strconv.ParseInt parses negative numbers as valid int64
		id, err := resolveLabelID("owner", "repo", "-1", mockSvc)

		assert.NoError(t, err)
		assert.Equal(t, int64(-1), id)
	})

	t.Run("resolveLabelID with zero", func(t *testing.T) {
		id, err := resolveLabelID("owner", "repo", "0", mockSvc)

		assert.NoError(t, err)
		assert.Equal(t, int64(0), id)
	})
}

// TestResolveLabelIDFromIssueOrRepo tests the new function that resolves labels
// from the issue's current labels first (works for org labels too)
func TestResolveLabelIDFromIssueOrRepo(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockSvc := mocks.NewMockForgejoService(ctrl)

	t.Run("resolves from issue labels (org label case)", func(t *testing.T) {
		issueLabels := []*models.Label{
			{ID: 100, Name: "ready-to-review"}, // This could be an org label
			{ID: 101, Name: "bug"},
		}

		// Should find the label in issue labels - no API call needed
		id, err := resolveLabelIDFromIssueOrRepo("owner", "repo", "ready-to-review", issueLabels, mockSvc)

		assert.NoError(t, err)
		assert.Equal(t, int64(100), id)
	})

	t.Run("resolves from issue labels case insensitive", func(t *testing.T) {
		issueLabels := []*models.Label{
			{ID: 100, Name: "Ready-To-Review"},
		}

		id, err := resolveLabelIDFromIssueOrRepo("owner", "repo", "ready-to-review", issueLabels, mockSvc)

		assert.NoError(t, err)
		assert.Equal(t, int64(100), id)
	})

	t.Run("falls back to repo labels when not in issue labels", func(t *testing.T) {
		issueLabels := []*models.Label{
			{ID: 100, Name: "bug"},
		}

		repoLabels := []*models.Label{
			{ID: 200, Name: "enhancement"},
		}

		mockSvc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return(repoLabels, nil)

		id, err := resolveLabelIDFromIssueOrRepo("owner", "repo", "enhancement", issueLabels, mockSvc)

		assert.NoError(t, err)
		assert.Equal(t, int64(200), id)
	})

	t.Run("returns error when label not found anywhere", func(t *testing.T) {
		issueLabels := []*models.Label{
			{ID: 100, Name: "bug"},
		}

		repoLabels := []*models.Label{
			{ID: 200, Name: "enhancement"},
		}

		mockSvc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return(repoLabels, nil)

		_, err := resolveLabelIDFromIssueOrRepo("owner", "repo", "nonexistent", issueLabels, mockSvc)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})

	t.Run("resolves numeric ID directly", func(t *testing.T) {
		issueLabels := []*models.Label{}

		id, err := resolveLabelIDFromIssueOrRepo("owner", "repo", "123", issueLabels, mockSvc)

		assert.NoError(t, err)
		assert.Equal(t, int64(123), id)
	})
}

// TestLabelOpsDoNotSendUpdatedTimestamp guards #37: label operations must leave
// IssueLabelsOption.Updated zero so the server stamps it. Sending time.Now() is
// rejected by Forgejo as "unallowed update date" under even ~1s of clock skew.
func TestLabelOpsDoNotSendUpdatedTimestamp(t *testing.T) {
	assertUpdatedZero := func(t *testing.T, opts models.IssueLabelsOption) {
		t.Helper()
		assert.True(t, time.Time(opts.Updated).IsZero(), "IssueLabelsOption.Updated must be zero (server stamps it); see #37")
	}

	t.Run("performSetLabels leaves Updated zero", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, opts models.IssueLabelsOption) ([]*models.Label, error) {
				assertUpdatedZero(t, opts)
				return []*models.Label{{ID: 1, Name: "bug"}}, nil
			})
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		err := performSetLabels(nil, []int64{42}, "owner", "repo", []string{"bug"}, mockSvc, mockOutput)
		assert.NoError(t, err)
	})

	t.Run("performBatchLabels add leaves Updated zero", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: []*models.Label{{ID: 1, Name: "bug"}}}, nil)
		mockSvc.EXPECT().
			AddIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, opts models.IssueLabelsOption) ([]*models.Label, error) {
				assertUpdatedZero(t, opts)
				return []*models.Label{{ID: 1, Name: "bug"}, {ID: 2, Name: "enhancement"}}, nil
			})
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		err := performBatchLabels(nil, []int64{42}, "owner", "repo", "enhancement", "", mockSvc, mockOutput)
		assert.NoError(t, err)
	})

	t.Run("performAtomicTransition leaves Updated zero", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: []*models.Label{{ID: 1, Name: "in-review"}}}, nil)
		mockSvc.EXPECT().
			ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, opts models.IssueLabelsOption) ([]*models.Label, error) {
				assertUpdatedZero(t, opts)
				return []*models.Label{{ID: 2, Name: "ready-to-merge"}}, nil
			})
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		err := performAtomicTransition(nil, []int64{42}, "owner", "repo", "in-review", "ready-to-merge", mockSvc, mockOutput)
		assert.NoError(t, err)
	})
}
