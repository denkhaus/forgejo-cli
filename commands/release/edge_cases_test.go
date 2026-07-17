package release

import (
	"io"
	"os"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformListReleasesEdgeCases(t *testing.T) {
	t.Run("handles nil release slice", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintReleases(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListReleases("owner", "repo", gomock.Any()).
			Return(nil, nil)

		err := performListReleases(mockOutput, mockSvc, "owner", "repo", 1, 10)
		require.NoError(t, err)
	})

	t.Run("handles single release", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintReleases(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListReleases("owner", "repo", gomock.Any()).
			Return([]*models.Release{defaultRelease(1, "v1.0.0")}, nil)

		err := performListReleases(mockOutput, mockSvc, "owner", "repo", 1, 10)
		require.NoError(t, err)
	})
}

func TestPerformCreateReleaseEdgeCases(t *testing.T) {
	t.Run("creates release with minimal fields", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			CreateRelease("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts any) (*models.Release, error) {
				return defaultRelease(1, "v1.0.0"), nil
			})

		opts := minimalCreateOption()
		err := performCreateRelease(mockOutput, mockSvc, "owner", "repo", opts)
		require.NoError(t, err)
	})

	t.Run("creates release with all fields", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			CreateRelease("owner", "repo", gomock.Any()).
			Return(defaultRelease(2, "v2.0.0"), nil)

		opts := fullCreateOption()
		err := performCreateRelease(mockOutput, mockSvc, "owner", "repo", opts)
		require.NoError(t, err)
	})
}

func TestPerformUpdateReleaseEdgeCases(t *testing.T) {
	t.Run("update with only tag name", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			UpdateRelease("owner", "repo", int64(1), gomock.Any()).
			Return(defaultRelease(1, "v1.0.0"), nil)

		opts := minimalEditOption("new-tag")
		err := performUpdateRelease(mockOutput, mockSvc, "owner", "repo", 1, opts)
		require.NoError(t, err)
	})

	t.Run("update clears draft flag", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			UpdateRelease("owner", "repo", int64(3), gomock.Any()).
			DoAndReturn(func(_, _ string, id int64, opts any) (*models.Release, error) {
				return defaultRelease(3, "v3.0.0"), nil
			})

		draft := false
		opts := forgejo_sdk.EditReleaseOption{IsDraft: &draft}
		err := performUpdateRelease(mockOutput, mockSvc, "owner", "repo", 3, opts)
		require.NoError(t, err)
	})
}

func TestPerformUploadAssetEdgeCases(t *testing.T) {
	t.Run("upload empty file", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		tmpFile, err := os.CreateTemp("", "empty-*.txt")
		require.NoError(t, err)
		defer os.Remove(tmpFile.Name())
		tmpFile.Close()

		expectedAsset := &models.Attachment{ID: 1, Name: "empty.txt", Size: 0}

		mockSvc.EXPECT().
			CreateReleaseAttachment("owner", "repo", int64(5), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, reader io.Reader, filename string) (*models.Attachment, error) {
				data, _ := io.ReadAll(reader)
				require.Empty(t, data)
				return expectedAsset, nil
			})

		file, _ := os.Open(tmpFile.Name())
		defer file.Close()

		err = performUploadAsset(mockOutput, mockSvc, "owner", "repo", 5, file, tmpFile.Name())
		require.NoError(t, err)
	})
}

func TestPerformListAssetsEdgeCases(t *testing.T) {
	t.Run("handles single asset", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		assets := []*models.Attachment{{ID: 1, Name: "asset1.bin", Size: 512}}

		mockSvc.EXPECT().
			ListReleaseAttachments("owner", "repo", int64(10), gomock.Any()).
			Return(assets, nil)

		err := performListAssets(mockOutput, mockSvc, "owner", "repo", 10)
		require.NoError(t, err)
	})

	t.Run("handles nil assets slice", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListReleaseAttachments("owner", "repo", int64(20), gomock.Any()).
			Return(nil, nil)

		err := performListAssets(mockOutput, mockSvc, "owner", "repo", 20)
		require.NoError(t, err)
	})
}

func TestPerformDeleteAssetEdgeCases(t *testing.T) {
	t.Run("delete with zero IDs", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteReleaseAttachment("owner", "repo", int64(0), int64(0)).
			Return(nil)

		err := performDeleteAsset(mockOutput, mockSvc, "owner", "repo", 0, 0)
		require.NoError(t, err)
	})
}

func TestPerformViewReleaseEdgeCases(t *testing.T) {
	t.Run("view with tag that looks like number", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		// Tag "123" is numeric, so it tries GetRelease first
		release := defaultRelease(123, "v123.0.0")
		mockSvc.EXPECT().
			GetRelease("owner", "repo", int64(123)).
			Return(release, nil)

		err := performViewRelease(mockOutput, mockSvc, "owner", "repo", "123")
		require.NoError(t, err)
	})

	t.Run("GetRelease returns nil without error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetRelease("owner", "repo", int64(999)).
			Return(nil, nil)

		err := performViewRelease(mockOutput, mockSvc, "owner", "repo", "999")
		require.NoError(t, err)
	})
}

// Helper functions for creating test options

func minimalCreateOption() forgejo_sdk.CreateReleaseOption {
	return forgejo_sdk.CreateReleaseOption{
		TagName: "v1.0.0",
	}
}

func fullCreateOption() forgejo_sdk.CreateReleaseOption {
	return forgejo_sdk.CreateReleaseOption{
		TagName:      "v2.0.0",
		Title:        "Full Release",
		Note:         "Full notes",
		Target:       "develop",
		IsDraft:      true,
		IsPrerelease: true,
	}
}

func minimalEditOption(tag string) forgejo_sdk.EditReleaseOption {
	return forgejo_sdk.EditReleaseOption{TagName: tag}
}
