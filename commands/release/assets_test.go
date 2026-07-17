package release

import (
	"errors"
	"io"
	"os"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformListAssets(t *testing.T) {
	t.Run("lists assets successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedAssets := []*models.Attachment{
			{ID: 1, Name: "asset1.tar.gz", Size: 1024},
			{ID: 2, Name: "asset2.zip", Size: 2048},
		}

		mockSvc.EXPECT().
			ListReleaseAttachments("owner", "repo", int64(10), gomock.Any()).
			Return(expectedAssets, nil)

		err := performListAssets(mockOutput, mockSvc, "owner", "repo", 10)
		require.NoError(t, err)
	})

	t.Run("handles empty asset list", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListReleaseAttachments("owner", "repo", int64(20), gomock.Any()).
			Return([]*models.Attachment{}, nil)

		err := performListAssets(mockOutput, mockSvc, "owner", "repo", 20)
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListReleaseAttachments("owner", "repo", int64(30), gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performListAssets(mockOutput, mockSvc, "owner", "repo", 30)
		require.Error(t, err)
	})
}

func TestPerformUploadAsset(t *testing.T) {
	t.Run("uploads asset successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		// Create a temporary file
		tmpFile, err := os.CreateTemp("", "test-asset-*.txt")
		require.NoError(t, err)
		defer os.Remove(tmpFile.Name())
		tmpFile.WriteString("test content")
		tmpFile.Close()

		expectedAsset := &models.Attachment{ID: 100, Name: "test-asset.txt", Size: 12}

		mockSvc.EXPECT().
			CreateReleaseAttachment("owner", "repo", int64(5), gomock.Any(), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, reader io.Reader, filename string) (*models.Attachment, error) {
				// Verify reader can be read
				data, _ := io.ReadAll(reader)
				require.Equal(t, "test content", string(data))
				require.Equal(t, tmpFile.Name(), filename)
				return expectedAsset, nil
			})

		// Reopen for reading
		file, err := os.Open(tmpFile.Name())
		require.NoError(t, err)
		defer file.Close()

		err = performUploadAsset(mockOutput, mockSvc, "owner", "repo", 5, file, tmpFile.Name())
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		tmpFile, err := os.CreateTemp("", "test-asset-*.txt")
		require.NoError(t, err)
		defer os.Remove(tmpFile.Name())
		tmpFile.Close()

		mockSvc.EXPECT().
			CreateReleaseAttachment("owner", "repo", int64(15), gomock.Any(), gomock.Any()).
			Return(nil, errors.New("upload failed"))

		// Reopen for reading
		file, err := os.Open(tmpFile.Name())
		require.NoError(t, err)
		defer file.Close()

		err = performUploadAsset(mockOutput, mockSvc, "owner", "repo", 15, file, tmpFile.Name())
		require.Error(t, err)
	})
}

func TestPerformDeleteAsset(t *testing.T) {
	t.Run("deletes asset successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteReleaseAttachment("owner", "repo", int64(8), int64(42)).
			Return(nil)

		err := performDeleteAsset(mockOutput, mockSvc, "owner", "repo", 8, 42)
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteReleaseAttachment("owner", "repo", int64(12), int64(99)).
			Return(errors.New("asset not found"))

		err := performDeleteAsset(mockOutput, mockSvc, "owner", "repo", 12, 99)
		require.Error(t, err)
	})

	t.Run("handles invalid asset ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		// The parse error happens before the service call, so no service call expected
		err := performDeleteAssetByName(mockOutput, mockSvc, "owner", "repo", 12, "invalid")
		require.Error(t, err)
	})

	t.Run("handles empty asset ID string", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performDeleteAssetByName(mockOutput, mockSvc, "owner", "repo", 12, "")
		require.Error(t, err)
	})

	t.Run("handles asset ID with spaces", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performDeleteAssetByName(mockOutput, mockSvc, "owner", "repo", 12, " 42 ")
		// ParseIndex should handle this
		require.Error(t, err)
	})
}
