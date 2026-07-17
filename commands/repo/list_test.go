package repo

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformListRepos(t *testing.T) {
	t.Run("single page - success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedRepos := []*models.Repository{
			{ID: 1, Name: "repo1"},
			{ID: 2, Name: "repo2"},
		}

		mockSvc.EXPECT().
			ListRepos(gomock.Any()).
			Return(expectedRepos, nil)
		mockOutput.EXPECT().Print(expectedRepos).Return(nil)

		err := performListRepos(mockOutput, mockSvc, 10, 1, false)
		require.NoError(t, err)
	})

	t.Run("fetch all - success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		// First call returns page 1, second returns empty (end)
		page1 := []*models.Repository{{ID: 1, Name: "repo1"}}
		page2 := []*models.Repository{}

		callCount := 0
		mockSvc.EXPECT().
			ListRepos(gomock.Any()).
			DoAndReturn(func(opts any) ([]*models.Repository, error) {
				callCount++
				if callCount == 1 {
					return page1, nil
				}
				return page2, nil
			}).MinTimes(1).MaxTimes(5)

		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		err := performListRepos(mockOutput, mockSvc, 10, 1, true)
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			ListRepos(gomock.Any()).
			Return(nil, errors.New("API error"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performListRepos(mockOutput, mockSvc, 10, 1, false)
		require.Error(t, err)
	})
}
