package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadFileConfig(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		wantURL   string
		wantToken string
		wantErr   bool
	}{
		{
			name: "valid config",
			content: `url: https://git.example.com
token: test-token-123
`,
			wantURL:   "https://git.example.com",
			wantToken: "test-token-123",
			wantErr:   false,
		},
		{
			name:      "empty file",
			content:   "",
			wantURL:   "",
			wantToken: "",
			wantErr:   false,
		},
		{
			name:      "partial config",
			content:   "url: https://git.example.com\n",
			wantURL:   "https://git.example.com",
			wantToken: "",
			wantErr:   false,
		},
		{
			name: "gopass directive (unquoted yaml tag)",
			content: `url: https://git.example.com
token: !gopass show -o gruppe/eintrag
`,
			wantURL:   "https://git.example.com",
			wantToken: "!gopass show -o gruppe/eintrag",
			wantErr:   false,
		},
		{
			name: "gopass directive (quoted string)",
			content: `url: https://git.example.com
token: "!gopass show -o gruppe/eintrag"
`,
			wantURL:   "https://git.example.com",
			wantToken: "!gopass show -o gruppe/eintrag",
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			configPath := filepath.Join(tmpDir, "config.yaml")
			if err := os.WriteFile(configPath, []byte(tt.content), 0600); err != nil {
				t.Fatalf("failed to write test config: %v", err)
			}

			cfg, err := loadFileConfig(configPath)
			if (err != nil) != tt.wantErr {
				t.Errorf("loadFileConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if cfg.URL != tt.wantURL {
				t.Errorf("loadFileConfig() URL = %v, want %v", cfg.URL, tt.wantURL)
			}
			if cfg.Token != tt.wantToken {
				t.Errorf("loadFileConfig() Token = %v, want %v", cfg.Token, tt.wantToken)
			}
		})
	}
}

func TestLoadFileConfigNotExist(t *testing.T) {
	cfg, err := loadFileConfig("/nonexistent/path/config.yaml")
	if err != nil {
		t.Errorf("loadFileConfig() should not error on missing file, got: %v", err)
	}
	if cfg.URL != "" || cfg.Token != "" {
		t.Errorf("loadFileConfig() should return empty config for missing file")
	}
}

func TestSaveFileConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	cfg := &fileConfig{
		URL:   "https://git.example.com",
		Token: "test-token-123",
	}

	if err := saveFileConfig(configPath, cfg); err != nil {
		t.Fatalf("saveFileConfig() error = %v", err)
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Fatal("saveFileConfig() did not create file")
	}

	info, err := os.Stat(configPath)
	if err != nil {
		t.Fatalf("failed to stat config file: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Errorf("saveFileConfig() permissions = %v, want 0600", info.Mode().Perm())
	}

	loaded, err := loadFileConfig(configPath)
	if err != nil {
		t.Fatalf("failed to load saved config: %v", err)
	}
	if loaded.URL != cfg.URL {
		t.Errorf("loaded URL = %v, want %v", loaded.URL, cfg.URL)
	}
	if loaded.Token != cfg.Token {
		t.Errorf("loaded Token = %v, want %v", loaded.Token, cfg.Token)
	}
}

func TestGetConfigPath(t *testing.T) {
	// getConfigPath no longer reads FORGEJO_CONFIG directly — the override arrives
	// via DI (ResolveConfigPath; see TestProvideServiceUsesDIConfigPath). Here we
	// only assert the default UserConfigDir path (ADR 0008).
	path, err := getConfigPath()
	if err != nil {
		t.Fatalf("getConfigPath() error = %v", err)
	}
	if path == "" {
		t.Error("getConfigPath() returned empty path")
	}
	if !filepath.IsAbs(path) {
		t.Errorf("getConfigPath() should return absolute path, got %v", path)
	}
	if !strings.HasSuffix(path, filepath.Join("forgejo-cli", "config.yaml")) {
		t.Errorf("getConfigPath() default path = %v, want suffix forgejo-cli/config.yaml", path)
	}
}
