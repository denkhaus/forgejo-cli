package repo

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformCreateRepo(t *testing.T) {
	t.Run("success public repo", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedRepo := &models.Repository{
			ID:      123,
			Name:    "new-repo",
			Private: false,
		}

		mockSvc.EXPECT().
			CreateRepo(gomock.Any()).
			DoAndReturn(func(opts forgejo_sdk.CreateRepoOption) (*models.Repository, error) {
				require.Equal(t, "new-repo", opts.Name)
				require.Equal(t, "test description", opts.Description)
				require.False(t, opts.Private)
				return expectedRepo, nil
			})
		mockOutput.EXPECT().Print(expectedRepo).Return(nil)

		err := performCreateRepo(mockOutput, mockSvc, "new-repo", "test description", false)
		require.NoError(t, err)
	})

	t.Run("success private repo", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedRepo := &models.Repository{
			ID:      456,
			Name:    "private-repo",
			Private: true,
		}

		mockSvc.EXPECT().
			CreateRepo(gomock.Any()).
			DoAndReturn(func(opts forgejo_sdk.CreateRepoOption) (*models.Repository, error) {
				require.Equal(t, "private-repo", opts.Name)
				require.True(t, opts.Private)
				return expectedRepo, nil
			})
		mockOutput.EXPECT().Print(expectedRepo).Return(nil)

		err := performCreateRepo(mockOutput, mockSvc, "private-repo", "", true)
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			CreateRepo(gomock.Any()).
			Return(nil, errors.New("repository already exists"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performCreateRepo(mockOutput, mockSvc, "existing-repo", "", false)
		require.Error(t, err)
	})
}
