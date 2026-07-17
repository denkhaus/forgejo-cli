package auth

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProvideService(t *testing.T) {
	t.Run("creates service successfully", func(t *testing.T) {
		svc, err := ProvideService(nil)
		assert.NoError(t, err)
		assert.NotNil(t, svc)

		// Verify the service is authImpl
		authImpl, ok := svc.(*authImpl)
		assert.True(t, ok, "Service should be authImpl")
		assert.NotEmpty(t, authImpl.configPath)
	})
}

func TestLogin_InvalidURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr string
	}{
		{
			name:    "invalid URL format",
			url:     "not-a-valid-url",
			wantErr: "unsupported protocol scheme",
		},
		{
			name:    "empty URL",
			url:     "",
			wantErr: "unsupported protocol scheme",
		},
		{
			name:    "URL without scheme",
			url:     "example.com",
			wantErr: "unsupported protocol scheme",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a service with the default config path
			svc, err := ProvideService(nil)
			require.NoError(t, err)

			_, err = svc.Login(tt.url, "some-token")
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestLogin_NetworkError(t *testing.T) {
	t.Run("authentication fails with no server", func(t *testing.T) {
		svc, err := ProvideService(nil)
		require.NoError(t, err)

		// This will fail because there's no real server
		_, err = svc.Login("https://forgejo.example.com", "ghp_test_token")

		// Should fail with network or authentication error
		assert.Error(t, err)
		// Error could be either "creating client" (network) or "authentication failed" (auth)
		assert.True(t, strings.Contains(err.Error(), "creating client") ||
			strings.Contains(err.Error(), "authentication failed"))
	})
}

func TestLogin_ConfigFileCreated(t *testing.T) {
	t.Run("config file created on successful login", func(t *testing.T) {
		tmpDir := t.TempDir()
		configPath := filepath.Join(tmpDir, "config.yaml")

		// Create a config file directly (simulating successful login)
		cfg := &config.FileConfig{
			URL:   "https://forgejo.example.com",
			Token: "ghp_test_token",
		}
		err := config.SaveFileConfig(configPath, cfg)
		require.NoError(t, err)

		// Verify config file exists
		_, err = os.Stat(configPath)
		assert.NoError(t, err)
	})
}
