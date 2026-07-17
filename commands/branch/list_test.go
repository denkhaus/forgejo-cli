package branch

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// defaultBranch creates a default branch fixture for tests.
func defaultBranch(name string) *models.Branch {
	return &models.Branch{
		Name: name,
		Commit: &models.PayloadCommit{
			ID: "abc123",
		},
	}
}

func TestPerformListBranches(t *testing.T) {
	t.Run("single page - success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedBranches := []*models.Branch{
			defaultBranch("main"),
			defaultBranch("develop"),
		}

		mockSvc.EXPECT().
			ListBranches("owner", "repo", gomock.Any()).
			Return(expectedBranches, nil)
		mockOutput.EXPECT().Print(expectedBranches).Return(nil)

		err := performListBranches(mockOutput, mockSvc, "owner", "repo", 10, 1, false)
		require.NoError(t, err)
	})

	t.Run("fetch all - success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		// First call returns page 1
		page1 := []*models.Branch{defaultBranch("main")}
		// Second call returns empty to signal end
		page2 := []*models.Branch{}

		callCount := 0
		mockSvc.EXPECT().
			ListBranches("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts any) ([]*models.Branch, error) {
				callCount++
				if callCount == 1 {
					return page1, nil
				}
				return page2, nil
			}).MinTimes(1).MaxTimes(5)

		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		err := performListBranches(mockOutput, mockSvc, "owner", "repo", 10, 1, true)
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			ListBranches("owner", "repo", gomock.Any()).
			Return(nil, errors.New("API error"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performListBranches(mockOutput, mockSvc, "owner", "repo", 10, 1, false)
		require.Error(t, err)
	})

	t.Run("fetch all with pagination error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			ListBranches("owner", "repo", gomock.Any()).
			Return(nil, errors.New("pagination error"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performListBranches(mockOutput, mockSvc, "owner", "repo", 10, 1, true)
		require.Error(t, err)
	})
}
