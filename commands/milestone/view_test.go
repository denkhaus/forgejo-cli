package milestone

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformViewMilestone(t *testing.T) {
	t.Run("view milestone by numeric ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedMilestone := defaultMilestone(123, "Sprint 1")

		mockSvc.EXPECT().
			GetMilestone("owner", "repo", int64(123)).
			Return(expectedMilestone, nil)

		err := performViewMilestone(mockOutput, mockSvc, "owner", "repo", "123")
		require.NoError(t, err)
	})

	t.Run("view milestone by name", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedMilestone := defaultMilestone(456, "Sprint 2")

		mockSvc.EXPECT().
			GetMilestoneByName("owner", "repo", "Sprint 2").
			Return(expectedMilestone, nil)

		err := performViewMilestone(mockOutput, mockSvc, "owner", "repo", "Sprint 2")
		require.NoError(t, err)
	})

	t.Run("GetMilestone propagates errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetMilestone("owner", "repo", int64(123)).
			Return(nil, errors.New("API error"))

		err := performViewMilestone(mockOutput, mockSvc, "owner", "repo", "123")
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

		err := performViewMilestone(mockOutput, mockSvc, "owner", "repo", "nonexistent")
		require.Error(t, err)
	})

	t.Run("handles nil milestone gracefully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetMilestone("owner", "repo", int64(789)).
			Return(nil, nil)

		err := performViewMilestone(mockOutput, mockSvc, "owner", "repo", "789")
		require.NoError(t, err)
	})

	t.Run("handles nil milestone gracefully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetMilestone("owner", "repo", int64(789)).
			Return(nil, nil)

		err := performViewMilestone(mockOutput, mockSvc, "owner", "repo", "789")
		require.NoError(t, err)
	})

	t.Run("GetMilestoneByName returns nil milestone", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetMilestoneByName("owner", "repo", "v1.0").
			Return(nil, nil)

		err := performViewMilestone(mockOutput, mockSvc, "owner", "repo", "v1.0")
		require.NoError(t, err)
	})
}
