package issue

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// TestPerformCreateAppliesLabels guards #36: the --label flag on `issue create`
// must be applied to the newly created issue (previously the flag was declared
// but never read, so issues were created with no labels).
func TestPerformCreateAppliesLabels(t *testing.T) {
	t.Run("applies labels via AddIssueLabels when labels provided", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			CreateIssue("owner", "repo", gomock.Any()).
			Return(&models.Issue{Index: 42, Title: "t"}, nil)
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

		err := performCreate(nil, "owner", "repo", "t", "b", []string{"bug"}, "", mockSvc, mockOutput)
		assert.NoError(t, err)
	})

	t.Run("errors loudly on unknown label name", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		// Resolution runs before create, so a bad label fails without creating
		// the issue (no orphan) — CreateIssue is never called.
		mockSvc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return([]*models.Label{{ID: 1, Name: "bug"}}, nil)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performCreate(nil, "owner", "repo", "t", "b", []string{"ghost"}, "", mockSvc, mockOutput)
		assert.Error(t, err)
	})

	t.Run("does not call AddIssueLabels when no labels", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			CreateIssue("owner", "repo", gomock.Any()).
			Return(&models.Issue{Index: 42, Title: "t"}, nil)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		err := performCreate(nil, "owner", "repo", "t", "b", nil, "", mockSvc, mockOutput)
		assert.NoError(t, err)
	})
}

// TestPerformCreatePropagatesCreateError ensures an API error on create is surfaced.
func TestPerformCreatePropagatesCreateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := mocks.NewMockOutputService(ctrl)

	mockSvc.EXPECT().
		CreateIssue("owner", "repo", gomock.Any()).
		Return(nil, assert.AnError)
	mockOutput.EXPECT().PrintError(assert.AnError).Return(nil)

	err := performCreate(nil, "owner", "repo", "t", "b", nil, "", mockSvc, mockOutput)
	assert.Error(t, err)
}

// TestCreateCmdFlags asserts the create command registers the inline --body
// flag and its --body-file companion (ADR 0012).
func TestCreateCmdFlags(t *testing.T) {
	cmd := CreateCmd()
	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["body"], "--body flag must be registered")
	assert.True(t, names["body-file"], "--body-file flag must be registered")
}
