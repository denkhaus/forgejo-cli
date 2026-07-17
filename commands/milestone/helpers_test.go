package milestone

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestResolveMilestoneIDErrorPaths(t *testing.T) {
	t.Run("GetMilestoneByName propagates errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)

		mockSvc.EXPECT().
			GetMilestoneByName("owner", "repo", "nonexistent").
			Return(nil, errors.New("not found"))

		_, err := resolveMilestoneID(mockSvc, "owner", "repo", "nonexistent")
		require.Error(t, err)
	})

	t.Run("handles zero ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)

		id, err := resolveMilestoneID(mockSvc, "owner", "repo", "0")
		require.NoError(t, err)
		require.Equal(t, int64(0), id)
	})
}

func TestDefaultMilestone(t *testing.T) {
	t.Run("creates valid milestone fixture", func(t *testing.T) {
		milestone := defaultMilestone(1, "v1.0")
		require.Equal(t, int64(1), milestone.ID)
		require.Equal(t, "v1.0", milestone.Title)
		require.NotNil(t, milestone)
	})
}

func TestPerformListMilestonesEdgeCases(t *testing.T) {
	t.Run("handles single milestone", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := newOutputMock(ctrl)

		mockSvc.EXPECT().
			ListMilestones("owner", "repo", gomock.Any()).
			Return([]*models.Milestone{defaultMilestone(1, "v1.0")}, nil)

		err := performListMilestones(mockOutput, mockSvc, "owner", "repo", "all")
		require.NoError(t, err)
	})

	t.Run("API returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListMilestones("owner", "repo", gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performListMilestones(mockOutput, mockSvc, "owner", "repo", "all")
		require.Error(t, err)
	})
}

func TestPerformCreateMilestoneEdgeCases(t *testing.T) {
	t.Run("handles nil deadline", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			CreateMilestone("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.CreateMilestoneOption) (*models.Milestone, error) {
				require.Nil(t, opts.Deadline)
				return defaultMilestone(1, "v1.0"), nil
			})

		opts := forgejo_sdk.CreateMilestoneOption{Title: "v1.0"}
		err := performCreateMilestone(mockOutput, mockSvc, "owner", "repo", opts)
		require.NoError(t, err)
	})
}

func TestPerformUpdateMilestoneEdgeCases(t *testing.T) {
	t.Run("handles zero ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			UpdateMilestone("owner", "repo", int64(0), gomock.Any()).
			Return(defaultMilestone(0, "zero"), nil)

		opts := forgejo_sdk.EditMilestoneOption{Title: "Zero"}
		err := performUpdateMilestone(mockOutput, mockSvc, "owner", "repo", 0, opts)
		require.NoError(t, err)
	})
}

func TestPerformDeleteMilestoneEdgeCases(t *testing.T) {
	t.Run("handles zero ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteMilestone("owner", "repo", int64(0)).
			Return(nil)

		err := performDeleteMilestone(mockOutput, mockSvc, "owner", "repo", 0)
		require.NoError(t, err)
	})
}
