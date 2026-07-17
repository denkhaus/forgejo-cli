package repo

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformViewRepo(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedRepo := &models.Repository{
			ID:      123,
			Name:    "test-repo",
			Private: false,
		}

		mockSvc.EXPECT().
			GetRepo("owner", "repo").
			Return(expectedRepo, nil)
		mockOutput.EXPECT().Print(expectedRepo).Return(nil)

		err := performViewRepo(mockOutput, mockSvc, "owner", "repo")
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			GetRepo("owner", "repo").
			Return(nil, errors.New("repository not found"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performViewRepo(mockOutput, mockSvc, "owner", "repo")
		require.Error(t, err)
	})
}
