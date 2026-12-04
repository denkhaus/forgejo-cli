package issue

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
	"go.uber.org/mock/gomock"
)

func TestLockCmd(t *testing.T) {
	cmd := LockCmd()
	assert.Equal(t, "lock", cmd.Name)

	// the server rejects a lock without a reason with 422 — the CLI gates it
	// client-side as a required flag
	var reasonRequired bool
	for _, f := range cmd.Flags {
		if sf, ok := f.(*cli.StringFlag); ok && sf.Name == "reason" {
			reasonRequired = sf.Required
		}
	}
	assert.True(t, reasonRequired, "reason flag must be required")
}

func TestUnlockCmd(t *testing.T) {
	cmd := UnlockCmd()
	assert.Equal(t, "unlock", cmd.Name)
}

func TestLockAction(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOut := mocks.NewMockOutputService(ctrl)

	t.Run("lock issue successfully", func(t *testing.T) {
		mockSvc.EXPECT().
			LockIssue("owner", "repo", int64(1), "off-topic").
			Return(nil)
		mockOut.EXPECT().PrintSuccess("Locked issue #1").Return(nil)

		err := doLock(mockOut, mockSvc, "owner", "repo", 1, "off-topic")
		assert.NoError(t, err)
	})

	t.Run("lock issue error surfaces 422 reason rejection", func(t *testing.T) {
		mockSvc.EXPECT().
			LockIssue("owner", "repo", int64(1), gomock.Any()).
			Return(errors.New("invalid or missing lock reason"))
		mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doLock(mockOut, mockSvc, "owner", "repo", 1, "")
		assert.Error(t, err)
	})

	t.Run("lock issue error surfaces 409 already locked", func(t *testing.T) {
		mockSvc.EXPECT().
			LockIssue("owner", "repo", int64(1), gomock.Any()).
			Return(errors.New("conflict: issue is already locked"))
		mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doLock(mockOut, mockSvc, "owner", "repo", 1, "off-topic")
		assert.Error(t, err)
	})
}

func TestUnlockAction(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOut := mocks.NewMockOutputService(ctrl)

	t.Run("unlock issue successfully", func(t *testing.T) {
		mockSvc.EXPECT().
			UnlockIssue("owner", "repo", int64(1)).
			Return(nil)
		mockOut.EXPECT().PrintSuccess("Unlocked issue #1").Return(nil)

		err := doUnlock(mockOut, mockSvc, "owner", "repo", 1)
		assert.NoError(t, err)
	})

	t.Run("unlock issue error", func(t *testing.T) {
		mockSvc.EXPECT().
			UnlockIssue("owner", "repo", int64(1)).
			Return(errors.New("unlock failed"))
		mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doUnlock(mockOut, mockSvc, "owner", "repo", 1)
		assert.Error(t, err)
	})
}
