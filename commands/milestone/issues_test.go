package milestone

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestIssuesCmd(t *testing.T) {
	cmd := IssuesCmd()
	assert.Equal(t, "issues", cmd.Name)
	assert.Equal(t, "<milestone-id-or-name>", cmd.ArgsUsage)

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	for _, want := range []string{"repo", "state", "output", "fields"} {
		assert.True(t, names[want], "missing flag %s", want)
	}
}

func TestPerformListMilestoneIssues(t *testing.T) {
	t.Run("list issues by numeric milestone ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintIssues(gomock.Any()).Return(nil)

		milestone := &models.Milestone{
			ID:           1,
			Title:        "v1.0",
			OpenIssues:   5,
			ClosedIssues: 10,
		}

		mockSvc.EXPECT().
			GetMilestone("owner", "repo", int64(1)).
			Return(milestone, nil)
		mockSvc.EXPECT().
			ListIssues("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.ListIssueOption) ([]*models.Issue, error) {
				require.Equal(t, []string{"v1.0"}, opts.Milestones)
				return []*models.Issue{}, nil
			})

		err := performListMilestoneIssues(mockOutput, mockSvc, "owner", "repo", "1", "all")
		require.NoError(t, err)
	})

	t.Run("list issues by milestone name", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintIssues(gomock.Any()).Return(nil)

		milestone := &models.Milestone{
			ID:           2,
			Title:        "Sprint 1",
			OpenIssues:   3,
			ClosedIssues: 7,
		}

		mockSvc.EXPECT().
			GetMilestoneByName("owner", "repo", "Sprint 1").
			Return(milestone, nil)
		mockSvc.EXPECT().
			ListIssues("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.ListIssueOption) ([]*models.Issue, error) {
				require.Equal(t, []string{"Sprint 1"}, opts.Milestones)
				return []*models.Issue{}, nil
			})

		err := performListMilestoneIssues(mockOutput, mockSvc, "owner", "repo", "Sprint 1", "all")
		require.NoError(t, err)
	})

	t.Run("filters by state open", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintIssues(gomock.Any()).Return(nil)

		milestone := &models.Milestone{ID: 1, Title: "v1.0"}

		mockSvc.EXPECT().
			GetMilestone("owner", "repo", int64(1)).
			Return(milestone, nil)
		mockSvc.EXPECT().
			ListIssues("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.ListIssueOption) ([]*models.Issue, error) {
				require.Equal(t, forgejo_sdk.StateType("open"), opts.State)
				return []*models.Issue{}, nil
			})

		err := performListMilestoneIssues(mockOutput, mockSvc, "owner", "repo", "1", "open")
		require.NoError(t, err)
	})

	t.Run("GetMilestone propagates errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetMilestone("owner", "repo", int64(999)).
			Return(nil, errors.New("milestone not found"))

		err := performListMilestoneIssues(mockOutput, mockSvc, "owner", "repo", "999", "all")
		require.Error(t, err)
	})

	t.Run("GetMilestoneByName propagates errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetMilestoneByName("owner", "repo", "nonexistent").
			Return(nil, errors.New("milestone not found"))

		err := performListMilestoneIssues(mockOutput, mockSvc, "owner", "repo", "nonexistent", "all")
		require.Error(t, err)
	})

	t.Run("ListIssues propagates errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		milestone := &models.Milestone{ID: 1, Title: "v1.0"}

		mockSvc.EXPECT().
			GetMilestone("owner", "repo", int64(1)).
			Return(milestone, nil)
		mockSvc.EXPECT().
			ListIssues("owner", "repo", gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performListMilestoneIssues(mockOutput, mockSvc, "owner", "repo", "1", "all")
		require.Error(t, err)
	})

	t.Run("handles empty issues list", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintIssues(gomock.Any()).Return(nil)

		milestone := &models.Milestone{ID: 1, Title: "v1.0", OpenIssues: 0, ClosedIssues: 5}

		mockSvc.EXPECT().
			GetMilestone("owner", "repo", int64(1)).
			Return(milestone, nil)
		mockSvc.EXPECT().
			ListIssues("owner", "repo", gomock.Any()).
			Return([]*models.Issue{}, nil)

		err := performListMilestoneIssues(mockOutput, mockSvc, "owner", "repo", "1", "all")
		require.NoError(t, err)
	})
}
