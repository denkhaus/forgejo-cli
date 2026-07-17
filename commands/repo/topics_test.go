package repo

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformListTopics(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedTopics := []string{"golang", "cli", "devops"}

		mockSvc.EXPECT().
			ListRepoTopics("owner", "repo", gomock.Any()).
			Return(expectedTopics, nil)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		err := performListTopics(mockOutput, mockSvc, "owner", "repo")
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			ListRepoTopics("owner", "repo", gomock.Any()).
			Return(nil, errors.New("API error"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performListTopics(mockOutput, mockSvc, "owner", "repo")
		require.Error(t, err)
	})
}

func TestPerformAddTopic(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			AddRepoTopic("owner", "repo", "golang").
			Return(nil)
		mockOutput.EXPECT().PrintSuccess("Added topic golang").Return(nil)

		err := performAddTopic(mockOutput, mockSvc, "owner", "repo", "golang")
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			AddRepoTopic("owner", "repo", "invalid-topic").
			Return(errors.New("invalid topic name"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performAddTopic(mockOutput, mockSvc, "owner", "repo", "invalid-topic")
		require.Error(t, err)
	})
}

func TestPerformRemoveTopic(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			DeleteRepoTopic("owner", "repo", "deprecated").
			Return(nil)
		mockOutput.EXPECT().PrintSuccess("Removed topic deprecated").Return(nil)

		err := performRemoveTopic(mockOutput, mockSvc, "owner", "repo", "deprecated")
		require.NoError(t, err)
	})

	t.Run("service error - topic not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			DeleteRepoTopic("owner", "repo", "nonexistent").
			Return(errors.New("topic not found"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performRemoveTopic(mockOutput, mockSvc, "owner", "repo", "nonexistent")
		require.Error(t, err)
	})
}

func TestPerformSetTopics(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		topics := []string{"golang", "cli", "tools"}

		mockSvc.EXPECT().
			SetRepoTopics("owner", "repo", topics).
			Return(nil)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		err := performSetTopics(mockOutput, mockSvc, "owner", "repo", topics)
		require.NoError(t, err)
	})

	t.Run("success empty list", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			SetRepoTopics("owner", "repo", []string{}).
			Return(nil)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		err := performSetTopics(mockOutput, mockSvc, "owner", "repo", []string{})
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			SetRepoTopics("owner", "repo", gomock.Any()).
			Return(errors.New("invalid topic name"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performSetTopics(mockOutput, mockSvc, "owner", "repo", []string{"invalid@topic"})
		require.Error(t, err)
	})
}
