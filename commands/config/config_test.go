package config

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestConfigCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "config", cmd.Name)
	assert.Equal(t, "Manage forgejo-cli configuration", cmd.Usage)
	assert.Len(t, cmd.Commands, 2)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["show"])
	assert.True(t, names["test"])
}

func TestShowCmd(t *testing.T) {
	cmd := showCmd()
	assert.Equal(t, "show", cmd.Name)
	assert.Equal(t, "Show effective configuration", cmd.Usage)
}

func TestTestCmd(t *testing.T) {
	cmd := testCmd()
	assert.Equal(t, "test", cmd.Name)
	assert.Equal(t, "Test the connection to the Forgejo server", cmd.Usage)
}

func TestPerformShow(t *testing.T) {
	t.Run("displays config with all fields", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockCfg := mocks.NewMockConfigService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockCfg.EXPECT().GetForgejoURL().Return("https://forgejo.example.com")
		mockCfg.EXPECT().GetForgejoToken().Return("token123")
		mockCfg.EXPECT().GetOutputFormat().Return("json")
		mockCfg.EXPECT().IsHintsEnabled().Return(true)

		mockOutput.EXPECT().Print(gomock.Any()).Return(nil).Do(func(data map[string]any) {
			assert.Equal(t, "https://forgejo.example.com", data["url"])
			assert.True(t, data["token_present"].(bool))
			assert.Equal(t, "json", data["output_format"])
			assert.True(t, data["hints_enabled"].(bool))
		})

		err := performShow(mockCfg, mockOutput)
		require.NoError(t, err)
	})

	t.Run("displays config with empty token", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockCfg := mocks.NewMockConfigService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockCfg.EXPECT().GetForgejoURL().Return("https://forgejo.example.com")
		mockCfg.EXPECT().GetForgejoToken().Return("")
		mockCfg.EXPECT().GetOutputFormat().Return("table")
		mockCfg.EXPECT().IsHintsEnabled().Return(false)

		mockOutput.EXPECT().Print(gomock.Any()).Return(nil).Do(func(data map[string]any) {
			assert.False(t, data["token_present"].(bool))
		})

		err := performShow(mockCfg, mockOutput)
		require.NoError(t, err)
	})

	t.Run("output service error is propagated", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockCfg := mocks.NewMockConfigService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockCfg.EXPECT().GetForgejoURL().Return("https://forgejo.example.com")
		mockCfg.EXPECT().GetForgejoToken().Return("token")
		mockCfg.EXPECT().GetOutputFormat().Return("json")
		mockCfg.EXPECT().IsHintsEnabled().Return(true)

		outputErr := errors.New("output failed")
		mockOutput.EXPECT().Print(gomock.Any()).Return(outputErr)

		err := performShow(mockCfg, mockOutput)
		require.Error(t, err)
		assert.Equal(t, outputErr, err)
	})
}

func TestPerformTest(t *testing.T) {
	t.Run("successful connection shows user info", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockCfg := mocks.NewMockConfigService(ctrl)
		mockForgejo := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockCfg.EXPECT().GetForgejoURL().Return("https://forgejo.example.com")
		mockForgejo.EXPECT().GetMyUserInfo().Return(&models.User{UserName: "testuser"}, nil)

		mockOutput.EXPECT().Print(gomock.Any()).Return(nil).Do(func(data map[string]any) {
			assert.Equal(t, "https://forgejo.example.com", data["url"])
			assert.True(t, data["ok"].(bool))
			assert.Equal(t, "testuser", data["user"])
		})

		err := performTest(mockCfg, mockForgejo, mockOutput)
		require.NoError(t, err)
	})

	t.Run("failed connection shows error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockCfg := mocks.NewMockConfigService(ctrl)
		mockForgejo := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		connErr := errors.New("connection failed")
		mockCfg.EXPECT().GetForgejoURL().Return("https://forgejo.example.com")
		mockForgejo.EXPECT().GetMyUserInfo().Return(nil, connErr)

		mockOutput.EXPECT().Print(gomock.Any()).Return(nil).Do(func(data map[string]any) {
			assert.Equal(t, "https://forgejo.example.com", data["url"])
			assert.False(t, data["ok"].(bool))
			assert.Contains(t, data["error"].(string), "connection failed")
		})

		err := performTest(mockCfg, mockForgejo, mockOutput)
		require.NoError(t, err)
	})

	t.Run("nil user result does not include user field", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockCfg := mocks.NewMockConfigService(ctrl)
		mockForgejo := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockCfg.EXPECT().GetForgejoURL().Return("https://forgejo.example.com")
		mockForgejo.EXPECT().GetMyUserInfo().Return(nil, nil)

		mockOutput.EXPECT().Print(gomock.Any()).Return(nil).Do(func(data map[string]any) {
			assert.True(t, data["ok"].(bool))
			_, hasUser := data["user"]
			assert.False(t, hasUser)
		})

		err := performTest(mockCfg, mockForgejo, mockOutput)
		require.NoError(t, err)
	})

	t.Run("output service error is propagated", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockCfg := mocks.NewMockConfigService(ctrl)
		mockForgejo := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockCfg.EXPECT().GetForgejoURL().Return("https://forgejo.example.com")
		mockForgejo.EXPECT().GetMyUserInfo().Return(&models.User{UserName: "testuser"}, nil)

		outputErr := errors.New("output failed")
		mockOutput.EXPECT().Print(gomock.Any()).Return(outputErr)

		err := performTest(mockCfg, mockForgejo, mockOutput)
		require.Error(t, err)
		assert.Equal(t, outputErr, err)
	})
}
