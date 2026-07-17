package repo

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformAddNote(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedNote := &models.Note{
			Commit: &models.Commit{
				SHA: "abc123",
			},
			Message: "Reviewed this commit",
		}

		mockSvc.EXPECT().
			SetNote("owner", "repo", "abc123", gomock.Any()).
			DoAndReturn(func(_, _, _ string, opts models.NoteOptions) (*models.Note, error) {
				require.Equal(t, "Reviewed this commit", opts.Message)
				return expectedNote, nil
			})
		mockOutput.EXPECT().Print(expectedNote).Return(nil)

		err := performAddNote(mockOutput, mockSvc, "owner", "repo", "abc123", "Reviewed this commit")
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			SetNote("owner", "repo", "abc123", gomock.Any()).
			Return(nil, errors.New("commit not found"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performAddNote(mockOutput, mockSvc, "owner", "repo", "abc123", "test message")
		require.Error(t, err)
	})
}

func TestPerformGetNote(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedNote := &models.Note{
			Commit: &models.Commit{
				SHA: "def456",
			},
			Message: "Needs review",
		}

		mockSvc.EXPECT().
			GetNote("owner", "repo", "def456").
			Return(expectedNote, nil)
		mockOutput.EXPECT().Print(expectedNote).Return(nil)

		err := performGetNote(mockOutput, mockSvc, "owner", "repo", "def456")
		require.NoError(t, err)
	})

	t.Run("service error - no note found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			GetNote("owner", "repo", "ghi789").
			Return(nil, errors.New("no note for commit"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performGetNote(mockOutput, mockSvc, "owner", "repo", "ghi789")
		require.Error(t, err)
	})
}
