package branch

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformUnprotectBranch(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			DeleteBranchProtection("owner", "repo", "main").
			Return(nil)
		mockOutput.EXPECT().PrintSuccess("Removed protection for branch main").Return(nil)

		err := performUnprotectBranch(mockOutput, mockSvc, "owner", "repo", "main")
		require.NoError(t, err)
	})

	t.Run("service error - branch not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			DeleteBranchProtection("owner", "repo", "nonexistent").
			Return(errors.New("branch not found"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performUnprotectBranch(mockOutput, mockSvc, "owner", "repo", "nonexistent")
		require.Error(t, err)
	})

	t.Run("service error - no protection to remove", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			DeleteBranchProtection("owner", "repo", "feature").
			Return(errors.New("branch protection not found"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performUnprotectBranch(mockOutput, mockSvc, "owner", "repo", "feature")
		require.Error(t, err)
	})

	t.Run("success on feature branch", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			DeleteBranchProtection("owner", "repo", "feature/new-auth").
			Return(nil)
		mockOutput.EXPECT().PrintSuccess("Removed protection for branch feature/new-auth").Return(nil)

		err := performUnprotectBranch(mockOutput, mockSvc, "owner", "repo", "feature/new-auth")
		require.NoError(t, err)
	})
}
