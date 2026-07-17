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

func TestPerformListCollaborators(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedUsers := []*models.User{
			{ID: 1, UserName: "alice"},
			{ID: 2, UserName: "bob"},
		}

		mockSvc.EXPECT().
			ListCollaborators("owner", "repo", gomock.Any()).
			Return(expectedUsers, nil)
		mockOutput.EXPECT().Print(expectedUsers).Return(nil)

		err := performListCollaborators(mockOutput, mockSvc, "owner", "repo")
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			ListCollaborators("owner", "repo", gomock.Any()).
			Return(nil, errors.New("API error"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performListCollaborators(mockOutput, mockSvc, "owner", "repo")
		require.Error(t, err)
	})
}

func TestPerformAddCollaborator(t *testing.T) {
	t.Run("success with permission", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			AddCollaborator("owner", "repo", "alice", gomock.Any()).
			DoAndReturn(func(_, _, _ string, opts forgejo_sdk.AddCollaboratorOption) error {
				require.NotNil(t, opts.Permission)
				require.Equal(t, forgejo_sdk.AccessModeWrite, *opts.Permission)
				return nil
			})
		mockOutput.EXPECT().PrintSuccess("Added collaborator alice").Return(nil)

		err := performAddCollaborator(mockOutput, mockSvc, "owner", "repo", "alice", "write")
		require.NoError(t, err)
	})

	t.Run("success without permission", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			AddCollaborator("owner", "repo", "bob", gomock.Any()).
			DoAndReturn(func(_, _, _ string, opts forgejo_sdk.AddCollaboratorOption) error {
				require.Nil(t, opts.Permission)
				return nil
			})
		mockOutput.EXPECT().PrintSuccess("Added collaborator bob").Return(nil)

		err := performAddCollaborator(mockOutput, mockSvc, "owner", "repo", "bob", "")
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			AddCollaborator("owner", "repo", "nonexistent", gomock.Any()).
			Return(errors.New("user not found"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performAddCollaborator(mockOutput, mockSvc, "owner", "repo", "nonexistent", "read")
		require.Error(t, err)
	})
}

func TestPerformRemoveCollaborator(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			DeleteCollaborator("owner", "repo", "bob").
			Return(nil)
		mockOutput.EXPECT().PrintSuccess("Removed collaborator bob").Return(nil)

		err := performRemoveCollaborator(mockOutput, mockSvc, "owner", "repo", "bob")
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			DeleteCollaborator("owner", "repo", "alice").
			Return(errors.New("user not a collaborator"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performRemoveCollaborator(mockOutput, mockSvc, "owner", "repo", "alice")
		require.Error(t, err)
	})
}
