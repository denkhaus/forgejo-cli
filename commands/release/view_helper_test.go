package release

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformViewRelease(t *testing.T) {
	t.Run("view release by numeric ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedRelease := defaultRelease(123, "v1.0.0")

		mockSvc.EXPECT().
			GetRelease("owner", "repo", int64(123)).
			Return(expectedRelease, nil)

		err := performViewRelease(mockOutput, mockSvc, "owner", "repo", "123")
		require.NoError(t, err)
	})

	t.Run("view release by tag name", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedRelease := defaultRelease(456, "v2.0.0")

		mockSvc.EXPECT().
			GetReleaseByTag("owner", "repo", "v2.0.0").
			Return(expectedRelease, nil)

		err := performViewRelease(mockOutput, mockSvc, "owner", "repo", "v2.0.0")
		require.NoError(t, err)
	})

	t.Run("GetRelease propagates errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetRelease("owner", "repo", int64(123)).
			Return(nil, errors.New("API error"))

		err := performViewRelease(mockOutput, mockSvc, "owner", "repo", "123")
		require.Error(t, err)
	})

	t.Run("GetReleaseByTag propagates errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetReleaseByTag("owner", "repo", "v3.0.0").
			Return(nil, errors.New("API error"))

		err := performViewRelease(mockOutput, mockSvc, "owner", "repo", "v3.0.0")
		require.Error(t, err)
	})

	t.Run("handles nil release gracefully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			GetRelease("owner", "repo", int64(789)).
			Return(nil, nil)

		err := performViewRelease(mockOutput, mockSvc, "owner", "repo", "789")
		require.NoError(t, err)
	})
}
