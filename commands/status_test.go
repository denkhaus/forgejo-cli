package commands

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestStatusCmd(t *testing.T) {
	cmd := StatusCmd()
	assert.Equal(t, "status", cmd.Name)
	assert.Equal(t, "Show authentication and connection status", cmd.Usage)
}

func TestPerformStatus(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService, *mocks.MockOutputService, *mocks.MockConfigService)
		wantErr   bool
	}{
		{
			name: "authenticated user",
			setupMock: func(forgejo *mocks.MockForgejoService, output *mocks.MockOutputService, cfg *mocks.MockConfigService) {
				cfg.EXPECT().GetForgejoURL().Return("https://forgejo.example.com")
				cfg.EXPECT().GetForgejoToken().Return("secret-token")
				forgejo.EXPECT().GetMyUserInfo().Return(&models.User{UserName: "testuser"}, nil)
				output.EXPECT().Print(gomock.Any()).DoAndReturn(func(data map[string]any) error {
					assert.Equal(t, "https://forgejo.example.com", data["url"])
					assert.Equal(t, true, data["token_present"])
					assert.Equal(t, true, data["authenticated"])
					assert.Equal(t, "testuser", data["user"])
					return nil
				})
			},
			wantErr: false,
		},
		{
			name: "unauthenticated - no token",
			setupMock: func(forgejo *mocks.MockForgejoService, output *mocks.MockOutputService, cfg *mocks.MockConfigService) {
				cfg.EXPECT().GetForgejoURL().Return("https://forgejo.example.com")
				cfg.EXPECT().GetForgejoToken().Return("")
				forgejo.EXPECT().GetMyUserInfo().Return(nil, errors.New("no token"))
				output.EXPECT().Print(gomock.Any()).DoAndReturn(func(data map[string]any) error {
					assert.Equal(t, "https://forgejo.example.com", data["url"])
					assert.Equal(t, false, data["token_present"])
					assert.Equal(t, false, data["authenticated"])
					return nil
				})
			},
			wantErr: false,
		},
		{
			name: "authenticated but API error",
			setupMock: func(forgejo *mocks.MockForgejoService, output *mocks.MockOutputService, cfg *mocks.MockConfigService) {
				cfg.EXPECT().GetForgejoURL().Return("https://forgejo.example.com")
				cfg.EXPECT().GetForgejoToken().Return("secret-token")
				forgejo.EXPECT().GetMyUserInfo().Return(nil, errors.New("API error"))
				output.EXPECT().Print(gomock.Any()).DoAndReturn(func(data map[string]any) error {
					assert.Equal(t, "https://forgejo.example.com", data["url"])
					assert.Equal(t, true, data["token_present"])
					assert.Equal(t, false, data["authenticated"])
					return nil
				})
			},
			wantErr: false,
		},
		{
			name: "print error",
			setupMock: func(forgejo *mocks.MockForgejoService, output *mocks.MockOutputService, cfg *mocks.MockConfigService) {
				cfg.EXPECT().GetForgejoURL().Return("https://forgejo.example.com")
				cfg.EXPECT().GetForgejoToken().Return("")
				forgejo.EXPECT().GetMyUserInfo().Return(nil, errors.New("no token"))
				output.EXPECT().Print(gomock.Any()).Return(errors.New("print failed"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockForgejo := mocks.NewMockForgejoService(ctrl)
			mockOutput := mocks.NewMockOutputService(ctrl)
			mockCfg := mocks.NewMockConfigService(ctrl)

			tt.setupMock(mockForgejo, mockOutput, mockCfg)

			err := performStatus(mockCfg, mockForgejo, mockOutput)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
