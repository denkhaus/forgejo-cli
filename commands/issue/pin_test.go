package issue

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestPinCmd(t *testing.T) {
	cmd := PinCmd()
	assert.Equal(t, "pin", cmd.Name)
	assert.Len(t, cmd.Commands, 2) // set + clear
}

func TestPinSetAction(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOut := mocks.NewMockOutputService(ctrl)

	t.Run("pin issue successfully", func(t *testing.T) {
		mockSvc.EXPECT().
			PinIssue("owner", "repo", int64(1)).
			Return(nil)
		mockOut.EXPECT().PrintSuccess("Pinned issue #1").Return(nil)

		err := doPin(mockOut, mockSvc, "owner", "repo", 1, true)
		assert.NoError(t, err)
	})

	t.Run("pin issue error", func(t *testing.T) {
		mockSvc.EXPECT().
			PinIssue("owner", "repo", int64(1)).
			Return(errors.New("pin failed"))
		mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doPin(mockOut, mockSvc, "owner", "repo", 1, true)
		assert.Error(t, err)
	})
}

func TestPinClearAction(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOut := mocks.NewMockOutputService(ctrl)

	t.Run("unpin issue successfully", func(t *testing.T) {
		mockSvc.EXPECT().
			UnpinIssue("owner", "repo", int64(1)).
			Return(nil)
		mockOut.EXPECT().PrintSuccess("Unpinned issue #1").Return(nil)

		err := doPin(mockOut, mockSvc, "owner", "repo", 1, false)
		assert.NoError(t, err)
	})

	t.Run("unpin issue error", func(t *testing.T) {
		mockSvc.EXPECT().
			UnpinIssue("owner", "repo", int64(1)).
			Return(errors.New("unpin failed"))
		mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doPin(mockOut, mockSvc, "owner", "repo", 1, false)
		assert.Error(t, err)
	})
}
