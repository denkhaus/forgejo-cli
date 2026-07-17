package branch

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestProtectCmd(t *testing.T) {
	cmd := ProtectCmd()
	assert.Equal(t, "protect", cmd.Name)
	assert.Equal(t, "<branch-name>", cmd.ArgsUsage)

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["repo"])
	assert.True(t, names["required-approvals"])
	assert.True(t, names["enable-push"])
}

func TestUnprotectCmd(t *testing.T) {
	cmd := UnprotectCmd()
	assert.Equal(t, "unprotect", cmd.Name)
	assert.Equal(t, "<branch-name>", cmd.ArgsUsage)
}

func TestPerformProtectBranch(t *testing.T) {
	t.Run("success with approvals required", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedBP := &models.BranchProtection{
			BranchName:        "main",
			EnablePush:        false,
			RequiredApprovals: 2,
		}

		mockSvc.EXPECT().
			CreateBranchProtection("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opt models.CreateBranchProtectionOption) (*models.BranchProtection, error) {
				assert.Equal(t, "main", opt.BranchName) //nolint:staticcheck // deprecated field asserted as production sets it
				assert.False(t, opt.EnablePush)
				assert.Equal(t, int64(2), opt.RequiredApprovals)
				return expectedBP, nil
			})
		mockOutput.EXPECT().Print(expectedBP).Return(nil)

		err := performProtectBranch(mockOutput, mockSvc, "owner", "repo", "main", false, 2)
		assert.NoError(t, err)
	})

	t.Run("success with push enabled", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedBP := &models.BranchProtection{
			BranchName:        "develop",
			EnablePush:        true,
			RequiredApprovals: 0,
		}

		mockSvc.EXPECT().
			CreateBranchProtection("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opt models.CreateBranchProtectionOption) (*models.BranchProtection, error) {
				assert.Equal(t, "develop", opt.BranchName) //nolint:staticcheck // deprecated field asserted as production sets it
				assert.True(t, opt.EnablePush)
				assert.Equal(t, int64(0), opt.RequiredApprovals)
				return expectedBP, nil
			})
		mockOutput.EXPECT().Print(expectedBP).Return(nil)

		err := performProtectBranch(mockOutput, mockSvc, "owner", "repo", "develop", true, 0)
		assert.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			CreateBranchProtection("owner", "repo", gomock.Any()).
			Return(nil, assert.AnError)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performProtectBranch(mockOutput, mockSvc, "owner", "repo", "nonexistent", false, 1)
		assert.Error(t, err)
	})

	t.Run("high approval count", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedBP := &models.BranchProtection{
			BranchName:        "release",
			EnablePush:        false,
			RequiredApprovals: 5,
		}

		mockSvc.EXPECT().
			CreateBranchProtection("owner", "repo", gomock.Any()).
			Return(expectedBP, nil)
		mockOutput.EXPECT().Print(expectedBP).Return(nil)

		err := performProtectBranch(mockOutput, mockSvc, "owner", "repo", "release", false, 5)
		assert.NoError(t, err)
	})
}
