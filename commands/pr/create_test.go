package pr

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// TestPerformCreateAppliesLabels guards #70: `pr create --label` must apply the
// label to the created PR. The previous implementation passed label names and
// swallowed the AddIssueLabels error, so labels were silently dropped.
func TestPerformCreateAppliesLabels(t *testing.T) {
	t.Run("applies labels via AddIssueLabels when labels provided", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			CreatePullRequest("owner", "repo", gomock.Any()).
			Return(&models.PullRequest{Index: 42, Title: "t"}, nil)
		// Labels resolve to IDs client-side (#70): "bug" -> 1.
		mockSvc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return([]*models.Label{{ID: 1, Name: "bug"}}, nil)
		mockSvc.EXPECT().
			AddIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, opts models.IssueLabelsOption) ([]*models.Label, error) {
				assert.Equal(t, []any{int64(1)}, opts.Labels)
				return []*models.Label{{ID: 1, Name: "bug"}}, nil
			})
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		err := performCreate("owner", "repo", "t", "b", "feature", "main", []string{"bug"}, mockSvc, mockOutput)
		assert.NoError(t, err)
	})

	t.Run("errors loudly on unknown label name", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		// Resolution runs before create, so a bad label fails without creating
		// the PR (no orphan) — CreatePullRequest is never called.
		mockSvc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return([]*models.Label{{ID: 1, Name: "bug"}}, nil)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performCreate("owner", "repo", "t", "b", "feature", "main", []string{"ghost"}, mockSvc, mockOutput)
		assert.Error(t, err)
	})

	t.Run("does not call AddIssueLabels when no labels", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			CreatePullRequest("owner", "repo", gomock.Any()).
			Return(&models.PullRequest{Index: 42, Title: "t"}, nil)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		err := performCreate("owner", "repo", "t", "b", "feature", "main", nil, mockSvc, mockOutput)
		assert.NoError(t, err)
	})
}

// TestPerformCreatePropagatesCreateError ensures an API error on PR create is surfaced.
func TestPerformCreatePropagatesCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := mocks.NewMockOutputService(ctrl)

	mockSvc.EXPECT().
		CreatePullRequest("owner", "repo", gomock.Any()).
		Return(nil, assert.AnError)
	mockOutput.EXPECT().PrintError(assert.AnError).Return(nil)

	err := performCreate("owner", "repo", "t", "b", "feature", "main", nil, mockSvc, mockOutput)
	assert.Error(t, err)
}
