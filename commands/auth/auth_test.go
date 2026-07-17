package auth

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
	"go.uber.org/mock/gomock"
)

func TestLoginCmd(t *testing.T) {
	cmd := LoginCmd()
	assert.Equal(t, "login", cmd.Name)
	assert.Equal(t, "Authenticate with a Forgejo server", cmd.Usage)
	assert.Len(t, cmd.Flags, 2)
	assert.NotNil(t, cmd.Action)

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["url"])
	assert.True(t, names["token"])
}

func TestLoginCmdFlags(t *testing.T) {
	cmd := LoginCmd()

	// Test url flag - type assert to StringFlag
	for _, f := range cmd.Flags {
		if sf, ok := f.(*cli.StringFlag); ok {
			if contains(sf.Names(), "url") {
				assert.Equal(t, "Forgejo server URL", sf.Usage)
				assert.True(t, sf.Required)
				assert.Equal(t, []string{"u"}, sf.Aliases)
			}
			if contains(sf.Names(), "token") {
				assert.Equal(t, "API token for authentication", sf.Usage)
				assert.True(t, sf.Required)
				assert.Equal(t, []string{"t"}, sf.Aliases)
			}
		}
	}
}

func TestLogoutCmd(t *testing.T) {
	cmd := LogoutCmd()
	assert.Equal(t, "logout", cmd.Name)
	assert.Equal(t, "Remove stored authentication credentials", cmd.Usage)
	assert.Len(t, cmd.Flags, 1)
	assert.NotNil(t, cmd.Action)

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["purge"])
}

func TestLogoutCmdFlags(t *testing.T) {
	cmd := LogoutCmd()

	// Test purge flag - type assert to BoolFlag
	for _, f := range cmd.Flags {
		if bf, ok := f.(*cli.BoolFlag); ok {
			if contains(bf.Names(), "purge") {
				assert.Equal(t, "Also remove the entire config directory", bf.Usage)
				assert.Equal(t, []string{"p"}, bf.Aliases)
				assert.False(t, bf.Required)
				assert.Equal(t, false, bf.Value)
			}
		}
	}
}

func TestPerformLogin(t *testing.T) {
	t.Run("successful login prints success message", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockAuth := mocks.NewMockAuthService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockAuth.EXPECT().Login("https://forgejo.example.com", "token123").Return("testuser", nil)
		mockOutput.EXPECT().PrintSuccess("Logged in as @testuser to https://forgejo.example.com").Return(nil)

		err := performLogin(mockAuth, mockOutput, "https://forgejo.example.com", "token123")
		require.NoError(t, err)
	})

	t.Run("login failure propagates error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockAuth := mocks.NewMockAuthService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		loginErr := errors.New("invalid credentials")
		mockAuth.EXPECT().Login("https://forgejo.example.com", "badtoken").Return("", loginErr)

		err := performLogin(mockAuth, mockOutput, "https://forgejo.example.com", "badtoken")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "login failed")
	})

	t.Run("output service error is propagated", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockAuth := mocks.NewMockAuthService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockAuth.EXPECT().Login("https://forgejo.example.com", "token123").Return("testuser", nil)
		outputErr := errors.New("output failed")
		mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(outputErr)

		err := performLogin(mockAuth, mockOutput, "https://forgejo.example.com", "token123")
		require.Error(t, err)
		assert.Equal(t, outputErr, err)
	})

	t.Run("formats success message correctly", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockAuth := mocks.NewMockAuthService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockAuth.EXPECT().Login("https://custom.forgejo.org", "abc123").Return("alice", nil)
		mockOutput.EXPECT().PrintSuccess("Logged in as @alice to https://custom.forgejo.org").Return(nil)

		err := performLogin(mockAuth, mockOutput, "https://custom.forgejo.org", "abc123")
		require.NoError(t, err)
	})
}

func TestPerformLogout(t *testing.T) {
	t.Run("successful logout without purge prints basic message", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockAuth := mocks.NewMockAuthService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockAuth.EXPECT().Logout(false).Return(nil)
		mockOutput.EXPECT().PrintSuccess("Logged out").Return(nil)

		err := performLogout(mockAuth, mockOutput, false)
		require.NoError(t, err)
	})

	t.Run("successful logout with purge prints purge message", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockAuth := mocks.NewMockAuthService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockAuth.EXPECT().Logout(true).Return(nil)
		mockOutput.EXPECT().PrintSuccess("Logged out and removed config directory").Return(nil)

		err := performLogout(mockAuth, mockOutput, true)
		require.NoError(t, err)
	})

	t.Run("logout service error is propagated", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockAuth := mocks.NewMockAuthService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		logoutErr := errors.New("config not found")
		mockAuth.EXPECT().Logout(false).Return(logoutErr)

		err := performLogout(mockAuth, mockOutput, false)
		require.Error(t, err)
		assert.Equal(t, logoutErr, err)
	})

	t.Run("output service error is propagated", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockAuth := mocks.NewMockAuthService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockAuth.EXPECT().Logout(false).Return(nil)
		outputErr := errors.New("output failed")
		mockOutput.EXPECT().PrintSuccess("Logged out").Return(outputErr)

		err := performLogout(mockAuth, mockOutput, false)
		require.Error(t, err)
		assert.Equal(t, outputErr, err)
	})
}

// contains checks if a string slice contains a value.
func contains(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}
