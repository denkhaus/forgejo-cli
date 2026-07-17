package branch

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformDeleteBranch(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			DeleteBranch("owner", "repo", "feature-branch").
			Return(nil)
		mockOutput.EXPECT().PrintSuccess("Deleted branch: feature-branch").Return(nil)

		err := performDeleteBranch(mockOutput, mockSvc, "owner", "repo", "feature-branch")
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			DeleteBranch("owner", "repo", "feature-branch").
			Return(errors.New("branch not found"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performDeleteBranch(mockOutput, mockSvc, "owner", "repo", "feature-branch")
		require.Error(t, err)
	})

	t.Run("delete protected branch - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			DeleteBranch("owner", "repo", "main").
			Return(errors.New("cannot delete protected branch"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performDeleteBranch(mockOutput, mockSvc, "owner", "repo", "main")
		require.Error(t, err)
	})
}
