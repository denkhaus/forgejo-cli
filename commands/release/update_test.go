package release

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformUpdateRelease(t *testing.T) {
	t.Run("update release by numeric ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		expectedRelease := defaultRelease(1, "v1.0.0")

		mockSvc.EXPECT().
			UpdateRelease("owner", "repo", int64(1), gomock.Any()).
			DoAndReturn(func(_, _ string, id int64, opts forgejo_sdk.EditReleaseOption) (*models.Release, error) {
				require.Equal(t, "Updated title", opts.Title)
				return expectedRelease, nil
			})

		opts := forgejo_sdk.EditReleaseOption{Title: "Updated title"}
		err := performUpdateRelease(mockOutput, mockSvc, "owner", "repo", 1, opts)
		require.NoError(t, err)
	})

	t.Run("update release by tag name (resolves to ID)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		release := defaultRelease(42, "v2.0.0")

		mockSvc.EXPECT().
			GetReleaseByTag("owner", "repo", "v2.0.0").
			Return(release, nil)
		mockSvc.EXPECT().
			UpdateRelease("owner", "repo", int64(42), gomock.Any()).
			Return(release, nil)

		opts := forgejo_sdk.EditReleaseOption{Note: forgejo_sdk.OptionalString("Updated notes")}
		err := performUpdateReleaseByTag(mockOutput, mockSvc, "owner", "repo", "v2.0.0", opts)
		require.NoError(t, err)
	})

	t.Run("update sets draft flag", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		expectedRelease := defaultRelease(3, "v3.0.0")

		mockSvc.EXPECT().
			UpdateRelease("owner", "repo", int64(3), gomock.Any()).
			DoAndReturn(func(_, _ string, id int64, opts forgejo_sdk.EditReleaseOption) (*models.Release, error) {
				require.NotNil(t, opts.IsDraft)
				require.True(t, *opts.IsDraft)
				return expectedRelease, nil
			})

		draft := true
		opts := forgejo_sdk.EditReleaseOption{IsDraft: &draft}
		err := performUpdateRelease(mockOutput, mockSvc, "owner", "repo", 3, opts)
		require.NoError(t, err)
	})

	t.Run("update sets prerelease flag", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		expectedRelease := defaultRelease(4, "v4.0.0")

		mockSvc.EXPECT().
			UpdateRelease("owner", "repo", int64(4), gomock.Any()).
			DoAndReturn(func(_, _ string, id int64, opts forgejo_sdk.EditReleaseOption) (*models.Release, error) {
				require.NotNil(t, opts.IsPrerelease)
				require.True(t, *opts.IsPrerelease)
				return expectedRelease, nil
			})

		prerelease := true
		opts := forgejo_sdk.EditReleaseOption{IsPrerelease: &prerelease}
		err := performUpdateRelease(mockOutput, mockSvc, "owner", "repo", 4, opts)
		require.NoError(t, err)
	})

	t.Run("GetReleaseByTag propagates errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetReleaseByTag("owner", "repo", "nonexistent").
			Return(nil, errors.New("not found"))

		opts := forgejo_sdk.EditReleaseOption{Title: "New title"}
		err := performUpdateReleaseByTag(mockOutput, mockSvc, "owner", "repo", "nonexistent", opts)
		require.Error(t, err)
	})

	t.Run("UpdateRelease propagates errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			UpdateRelease("owner", "repo", int64(5), gomock.Any()).
			Return(nil, errors.New("API error"))

		opts := forgejo_sdk.EditReleaseOption{Title: "New title"}
		err := performUpdateRelease(mockOutput, mockSvc, "owner", "repo", 5, opts)
		require.Error(t, err)
	})
}

// TestNoteOption guards forgejo-cli #138: release update must NOT send a note
// (opts.Note == nil → "body" omitted via omitempty → existing notes preserved)
// when neither --note nor --note-file is set. A set note (incl. "") wraps to
// OptionalString. NOTE: this guards the WIRE contract only — Forgejo v16 treats
// body="" as a no-op (server ignores it), so --note "" does not clear notes on
// v16; see TestReleaseUpdatePreservesUnsetFields (integration).
func TestNoteOption(t *testing.T) {
	t.Run("not set -> nil (preserves existing notes)", func(t *testing.T) {
		require.Nil(t, noteOption(false, ""))
	})
	t.Run("set non-empty -> OptionalString(note)", func(t *testing.T) {
		got := noteOption(true, "new notes")
		require.NotNil(t, got)
		require.Equal(t, "new notes", *got)
	})
	t.Run(`set empty -> OptionalString("") for a wire-level clear (v16 server no-op)`, func(t *testing.T) {
		got := noteOption(true, "")
		require.NotNil(t, got)
		require.Equal(t, "", *got)
	})
}
