package release

import (
	"context"
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformListReleasesErrorPaths(t *testing.T) {
	t.Run("context cancellation error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListReleases("owner", "repo", gomock.Any()).
			Return(nil, context.DeadlineExceeded)

		err := performListReleases(mockOutput, mockSvc, "owner", "repo", 1, 10)
		require.Error(t, err)
	})

	t.Run("network error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListReleases("owner", "repo", gomock.Any()).
			Return(nil, errors.New("network unreachable"))

		err := performListReleases(mockOutput, mockSvc, "owner", "repo", 1, 10)
		require.Error(t, err)
	})
}

func TestPerformViewReleaseErrorPaths(t *testing.T) {
	t.Run("GetReleaseByTag returns nil without error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		// Non-numeric arg falls through to GetReleaseByTag
		mockSvc.EXPECT().
			GetReleaseByTag("owner", "repo", "nonexistent").
			Return(nil, nil)

		err := performViewRelease(mockOutput, mockSvc, "owner", "repo", "nonexistent")
		require.NoError(t, err)
	})

	t.Run("GetRelease returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetRelease("owner", "repo", int64(1)).
			Return(nil, errors.New("release not found"))

		err := performViewRelease(mockOutput, mockSvc, "owner", "repo", "1")
		require.Error(t, err)
	})
}

func TestPerformCreateReleaseErrorPaths(t *testing.T) {
	t.Run("CreateRelease with timeout", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			CreateRelease("owner", "repo", gomock.Any()).
			Return(nil, context.DeadlineExceeded)

		opts := forgejo_sdk.CreateReleaseOption{TagName: "v1.0.0"}
		err := performCreateRelease(mockOutput, mockSvc, "owner", "repo", opts)
		require.Error(t, err)
	})

	t.Run("CreateRelease with validation error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			CreateRelease("owner", "repo", gomock.Any()).
			Return(nil, errors.New("tag already exists"))

		opts := forgejo_sdk.CreateReleaseOption{TagName: "v1.0.0"}
		err := performCreateRelease(mockOutput, mockSvc, "owner", "repo", opts)
		require.Error(t, err)
	})
}

func TestPerformUpdateReleaseErrorPaths(t *testing.T) {
	t.Run("UpdateRelease with conflict", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			UpdateRelease("owner", "repo", int64(1), gomock.Any()).
			Return(nil, errors.New("conflict: release modified by another user"))

		opts := forgejo_sdk.EditReleaseOption{Title: "New Title"}
		err := performUpdateRelease(mockOutput, mockSvc, "owner", "repo", 1, opts)
		require.Error(t, err)
	})
}

func TestPerformDeleteReleaseErrorPaths(t *testing.T) {
	t.Run("DeleteRelease with unauthorized error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteRelease("owner", "repo", int64(1)).
			Return(errors.New("unauthorized: token has no delete permission"))

		err := performDeleteRelease(mockOutput, mockSvc, "owner", "repo", 1)
		require.Error(t, err)
	})
}

func TestPerformListAssetsErrorPaths(t *testing.T) {
	t.Run("release not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListReleaseAttachments("owner", "repo", int64(999), gomock.Any()).
			Return(nil, errors.New("release not found"))

		err := performListAssets(mockOutput, mockSvc, "owner", "repo", 999)
		require.Error(t, err)
	})
}

func TestPerformDeleteAssetErrorPaths(t *testing.T) {
	t.Run("asset not found in release", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteReleaseAttachment("owner", "repo", int64(10), int64(999)).
			Return(errors.New("attachment not found"))

		err := performDeleteAsset(mockOutput, mockSvc, "owner", "repo", 10, 999)
		require.Error(t, err)
	})

	t.Run("unauthorized asset deletion", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteReleaseAttachment("owner", "repo", int64(5), int64(7)).
			Return(errors.New("unauthorized"))

		err := performDeleteAsset(mockOutput, mockSvc, "owner", "repo", 5, 7)
		require.Error(t, err)
	})
}

func TestPerformUpdateReleaseByTagErrorPaths(t *testing.T) {
	t.Run("tag resolves but update fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		// GetReleaseByTag succeeds, then performUpdateRelease is called which fails
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		release := defaultRelease(42, "v2.0.0")

		mockSvc.EXPECT().
			GetReleaseByTag("owner", "repo", "v2.0.0").
			Return(release, nil)
		mockSvc.EXPECT().
			UpdateRelease("owner", "repo", int64(42), gomock.Any()).
			Return(nil, errors.New("update failed"))

		opts := forgejo_sdk.EditReleaseOption{Title: "New Title"}
		err := performUpdateReleaseByTag(mockOutput, mockSvc, "owner", "repo", "v2.0.0", opts)
		require.Error(t, err)
	})
}

// TestNilHandling verifies nil pointer handling
func TestNilHandling(t *testing.T) {
	t.Run("defaultRelease with nil author", func(t *testing.T) {
		release := defaultRelease(1, "v1.0.0")
		require.NotNil(t, release.Author)
	})

	t.Run("performViewRelease handles nil from GetReleaseByTag", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetReleaseByTag("owner", "repo", "v1.0.0").
			Return(nil, nil)

		err := performViewRelease(mockOutput, mockSvc, "owner", "repo", "v1.0.0")
		require.NoError(t, err)
	})
}

// TestReleaseFixtures verifies fixture data
func TestReleaseFixtures(t *testing.T) {
	t.Run("defaultRelease creates complete fixture", func(t *testing.T) {
		release := defaultRelease(123, "v1.2.3")
		require.Equal(t, int64(123), release.ID)
		require.Equal(t, "v1.2.3", release.TagName)
		require.Equal(t, "Release v1.2.3", release.Title)
		require.NotNil(t, release.Author)
		require.Equal(t, "testuser", release.Author.UserName)
	})
}
