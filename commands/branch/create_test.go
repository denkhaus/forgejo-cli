package branch

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformCreateBranch(t *testing.T) {
	t.Run("success with default ref", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedBranch := &models.Branch{
			Name: "feature-xyz",
			Commit: &models.PayloadCommit{
				ID: "def456",
			},
		}

		mockSvc.EXPECT().
			CreateBranch("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.CreateBranchOption) (*models.Branch, error) {
				require.Equal(t, "feature-xyz", opts.BranchName)
				require.Equal(t, "main", opts.OldBranchName)
				return expectedBranch, nil
			})
		mockOutput.EXPECT().Print(expectedBranch).Return(nil)

		err := performCreateBranch(mockOutput, mockSvc, "owner", "repo", "feature-xyz", "main")
		require.NoError(t, err)
	})

	t.Run("success with custom ref", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedBranch := &models.Branch{
			Name: "feature-abc",
			Commit: &models.PayloadCommit{
				ID: "ghi789",
			},
		}

		mockSvc.EXPECT().
			CreateBranch("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.CreateBranchOption) (*models.Branch, error) {
				require.Equal(t, "feature-abc", opts.BranchName)
				require.Equal(t, "develop", opts.OldBranchName)
				return expectedBranch, nil
			})
		mockOutput.EXPECT().Print(expectedBranch).Return(nil)

		err := performCreateBranch(mockOutput, mockSvc, "owner", "repo", "feature-abc", "develop")
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			CreateBranch("owner", "repo", gomock.Any()).
			Return(nil, errors.New("branch already exists"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performCreateBranch(mockOutput, mockSvc, "owner", "repo", "existing-branch", "main")
		require.Error(t, err)
	})

	t.Run("create from commit SHA", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		commitSHA := "abc123def456"
		expectedBranch := &models.Branch{
			Name: "branch-from-sha",
			Commit: &models.PayloadCommit{
				ID: "new123",
			},
		}

		mockSvc.EXPECT().
			CreateBranch("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.CreateBranchOption) (*models.Branch, error) {
				require.Equal(t, "branch-from-sha", opts.BranchName)
				require.Equal(t, commitSHA, opts.OldBranchName)
				return expectedBranch, nil
			})
		mockOutput.EXPECT().Print(expectedBranch).Return(nil)

		err := performCreateBranch(mockOutput, mockSvc, "owner", "repo", "branch-from-sha", commitSHA)
		require.NoError(t, err)
	})
}
