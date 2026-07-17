package release

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformDeleteRelease(t *testing.T) {
	t.Run("deletes release successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteRelease("owner", "repo", int64(123)).
			Return(nil)

		err := performDeleteRelease(mockOutput, mockSvc, "owner", "repo", 123)
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteRelease("owner", "repo", int64(456)).
			Return(errors.New("API error"))

		err := performDeleteRelease(mockOutput, mockSvc, "owner", "repo", 456)
		require.Error(t, err)
	})

	t.Run("handles not found error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			DeleteRelease("owner", "repo", int64(999)).
			Return(errors.New("release not found"))

		err := performDeleteRelease(mockOutput, mockSvc, "owner", "repo", 999)
		require.Error(t, err)
	})
}
