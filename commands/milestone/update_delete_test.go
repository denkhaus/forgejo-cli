package milestone

import (
	"errors"
	"testing"
	"time"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformUpdateMilestone(t *testing.T) {
	t.Run("update milestone by numeric ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedMilestone := defaultMilestone(1, "Updated Title")

		mockSvc.EXPECT().
			UpdateMilestone("owner", "repo", int64(1), gomock.Any()).
			DoAndReturn(func(_, _ string, id int64, opts forgejo_sdk.EditMilestoneOption) (*models.Milestone, error) {
				require.Equal(t, "Updated Title", opts.Title)
				return expectedMilestone, nil
			})

		opts := forgejo_sdk.EditMilestoneOption{Title: "Updated Title"}
		err := performUpdateMilestone(mockOutput, mockSvc, "owner", "repo", 1, opts)
		require.NoError(t, err)
	})

	t.Run("update milestone by name (resolves to ID)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		milestone := defaultMilestone(42, "Sprint 2")

		mockSvc.EXPECT().
			GetMilestoneByName("owner", "repo", "Sprint 2").
			Return(milestone, nil)
		mockSvc.EXPECT().
			UpdateMilestone("owner", "repo", int64(42), gomock.Any()).
			Return(milestone, nil)

		opts := forgejo_sdk.EditMilestoneOption{Title: "New Title"}
		err := performUpdateMilestoneByName(mockOutput, mockSvc, "owner", "repo", "Sprint 2", opts)
		require.NoError(t, err)
	})

	t.Run("update milestone with state", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedMilestone := defaultMilestone(3, "v3.0")
		expectedMilestone.State = models.StateType("closed")

		mockSvc.EXPECT().
			UpdateMilestone("owner", "repo", int64(3), gomock.Any()).
			DoAndReturn(func(_, _ string, id int64, opts forgejo_sdk.EditMilestoneOption) (*models.Milestone, error) {
				require.NotNil(t, opts.State)
				require.Equal(t, models.StateType("closed"), *opts.State)
				return expectedMilestone, nil
			})

		state := models.StateType("closed")
		opts := forgejo_sdk.EditMilestoneOption{State: &state}
		err := performUpdateMilestone(mockOutput, mockSvc, "owner", "repo", 3, opts)
		require.NoError(t, err)
	})

	t.Run("update milestone with deadline", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedMilestone := defaultMilestone(4, "v4.0")

		mockSvc.EXPECT().
			UpdateMilestone("owner", "repo", int64(4), gomock.Any()).
			DoAndReturn(func(_, _ string, id int64, opts forgejo_sdk.EditMilestoneOption) (*models.Milestone, error) {
				require.NotNil(t, opts.Deadline)
				return expectedMilestone, nil
			})

		due := time.Now()
		opts := forgejo_sdk.EditMilestoneOption{Deadline: &due}
		err := performUpdateMilestone(mockOutput, mockSvc, "owner", "repo", 4, opts)
		require.NoError(t, err)
	})

	t.Run("GetMilestoneByName propagates errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetMilestoneByName("owner", "repo", "nonexistent").
			Return(nil, errors.New("not found"))

		opts := forgejo_sdk.EditMilestoneOption{Title: "New Title"}
		err := performUpdateMilestoneByName(mockOutput, mockSvc, "owner", "repo", "nonexistent", opts)
		require.Error(t, err)
	})

	t.Run("UpdateMilestone propagates errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			UpdateMilestone("owner", "repo", int64(5), gomock.Any()).
			Return(nil, errors.New("API error"))

		opts := forgejo_sdk.EditMilestoneOption{Title: "New Title"}
		err := performUpdateMilestone(mockOutput, mockSvc, "owner", "repo", 5, opts)
		require.Error(t, err)
	})
}

func TestPerformDeleteMilestone(t *testing.T) {
	t.Run("delete milestone successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteMilestone("owner", "repo", int64(123)).
			Return(nil)

		err := performDeleteMilestone(mockOutput, mockSvc, "owner", "repo", 123)
		require.NoError(t, err)
	})

	t.Run("delete milestone by name (resolves to ID)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		milestone := defaultMilestone(456, "Sprint 3")

		mockSvc.EXPECT().
			GetMilestoneByName("owner", "repo", "Sprint 3").
			Return(milestone, nil)
		mockSvc.EXPECT().
			DeleteMilestone("owner", "repo", int64(456)).
			Return(nil)

		err := performDeleteMilestoneByName(mockOutput, mockSvc, "owner", "repo", "Sprint 3")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteMilestone("owner", "repo", int64(789)).
			Return(errors.New("API error"))

		err := performDeleteMilestone(mockOutput, mockSvc, "owner", "repo", 789)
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
			Return(nil, errors.New("not found"))

		err := performDeleteMilestoneByName(mockOutput, mockSvc, "owner", "repo", "nonexistent")
		require.Error(t, err)
	})
}
