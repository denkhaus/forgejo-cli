package repo

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformMirrorSync(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			MirrorSync("owner", "repo").
			Return(nil)
		mockOutput.EXPECT().PrintSuccess("Mirror sync queued").Return(nil)

		err := performMirrorSync(mockOutput, mockSvc, "owner", "repo")
		require.NoError(t, err)
	})

	t.Run("service error - not a mirror", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			MirrorSync("owner", "repo").
			Return(errors.New("repository is not a mirror"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performMirrorSync(mockOutput, mockSvc, "owner", "repo")
		require.Error(t, err)
	})
}
