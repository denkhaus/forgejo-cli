package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samber/do/v2"
)

func TestProvideService(t *testing.T) {
	// Create a temporary directory for test configs
	tmpDir := t.TempDir()
	nonexistentConfig := filepath.Join(tmpDir, "nonexistent.yaml")

	tests := []struct {
		name       string
		envURL     string
		envToken   string
		envFormat  string
		envNoHints string
		configPath string
		wantURL    string
		wantToken  string
		wantFormat string
		wantHints  bool
		wantErr    bool
	}{
		{
			name:       "default values (no config)",
			configPath: nonexistentConfig,
			wantErr:    true, // Requires FORGEJO_URL and FORGEJO_TOKEN
		},
		{
			name:       "with forgejo config",
			envURL:     "https://forgejo.example.com",
			envToken:   "test-token",
			configPath: nonexistentConfig,
			wantURL:    "https://forgejo.example.com",
			wantToken:  "test-token",
			wantFormat: "json",
			wantHints:  true,
			wantErr:    false,
		},
		{
			name:       "with json output",
			envURL:     "https://forgejo.example.com",
			envToken:   "test-token",
			envFormat:  "json",
			configPath: nonexistentConfig,
			wantURL:    "https://forgejo.example.com",
			wantToken:  "test-token",
			wantFormat: "json",
			wantHints:  true,
			wantErr:    false,
		},
		{
			name:       "with hints disabled",
			envURL:     "https://forgejo.example.com",
			envToken:   "test-token",
			envNoHints: "true",
			configPath: nonexistentConfig,
			wantURL:    "https://forgejo.example.com",
			wantToken:  "test-token",
			wantFormat: "json",
			wantHints:  false,
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set environment deterministically. Empty values explicitly unset any
			// inherited env (e.g. direnv FORGEJO_URL/FORGEJO_TOKEN) so the "no
			// config" case is reproducible regardless of the host shell. Each var
			// is restored to its prior state (set or unset) when the subtest ends.
			setOrUnsetEnv := func(key, val string) {
				t.Helper()
				prev, hadPrev := os.LookupEnv(key)
				if val == "" {
					_ = os.Unsetenv(key)
				} else {
					_ = os.Setenv(key, val)
				}
				t.Cleanup(func() {
					if hadPrev {
						_ = os.Setenv(key, prev)
					} else {
						_ = os.Unsetenv(key)
					}
				})
			}
			setOrUnsetEnv("FORGEJO_URL", tt.envURL)
			setOrUnsetEnv("FORGEJO_TOKEN", tt.envToken)
			setOrUnsetEnv("OUTPUT_FORMAT", tt.envFormat)
			setOrUnsetEnv("OUTPUT_NO_HINTS", tt.envNoHints)

			// Create service with config path
			injector := do.New()
			do.ProvideValue(injector, tt.configPath)
			do.Provide(injector, provideServiceWithPath)
			svc, err := do.Invoke[ConfigService](injector)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ProvideService() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			// Verify interface compliance
			var _ = svc

			// Check values
			if got := svc.GetForgejoURL(); got != tt.wantURL {
				t.Errorf("GetForgejoURL() = %v, want %v", got, tt.wantURL)
			}
			if got := svc.GetForgejoToken(); got != tt.wantToken {
				t.Errorf("GetForgejoToken() = %v, want %v", got, tt.wantToken)
			}
			if got := svc.GetOutputFormat(); got != tt.wantFormat {
				t.Errorf("GetOutputFormat() = %v, want %v", got, tt.wantFormat)
			}
			if got := svc.IsHintsEnabled(); got != tt.wantHints {
				t.Errorf("IsHintsEnabled() = %v, want %v", got, tt.wantHints)
			}
		})
	}
}

func TestConfigServiceDefaults(t *testing.T) {
	// Test that config service requires credentials
	_ = os.Unsetenv("FORGEJO_URL")
	_ = os.Unsetenv("FORGEJO_TOKEN")
	_ = os.Unsetenv("OUTPUT_FORMAT")
	_ = os.Unsetenv("OUTPUT_NO_HINTS")

	// Use non-existent config path to ensure no file config is loaded
	tmpDir := t.TempDir()
	nonexistentConfig := filepath.Join(tmpDir, "nonexistent.yaml")

	injector := do.New()
	do.ProvideValue(injector, nonexistentConfig)
	do.Provide(injector, provideServiceWithPath)
	_, err := do.Invoke[ConfigService](injector)
	if err == nil {
		t.Fatal("ProvideService() should fail without FORGEJO_URL and FORGEJO_TOKEN")
	}
	if !errors.Is(err, ErrNoConfig) {
		t.Errorf("expected ErrNoConfig, got: %v", err)
	}
}

func TestEnvOverridesFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	content := `url: https://file.example.com
token: file-token
`
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	t.Setenv("FORGEJO_URL", "https://env.example.com")
	t.Setenv("FORGEJO_TOKEN", "env-token")

	injector := do.New()
	do.ProvideValue(injector, configPath)
	do.Provide(injector, provideServiceWithPath)

	cfg, err := do.Invoke[ConfigService](injector)
	if err != nil {
		t.Fatalf("failed to create config service: %v", err)
	}

	if cfg.GetForgejoURL() != "https://env.example.com" {
		t.Errorf("GetForgejoURL() = %v, want https://env.example.com", cfg.GetForgejoURL())
	}
	if cfg.GetForgejoToken() != "env-token" {
		t.Errorf("GetForgejoToken() = %v, want env-token", cfg.GetForgejoToken())
	}
}

func TestFileOnlyConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	content := `url: https://file.example.com
token: file-token
`
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	t.Setenv("FORGEJO_URL", "")
	t.Setenv("FORGEJO_TOKEN", "")

	injector := do.New()
	do.ProvideValue(injector, configPath)
	do.Provide(injector, provideServiceWithPath)

	cfg, err := do.Invoke[ConfigService](injector)
	if err != nil {
		t.Fatalf("failed to create config service: %v", err)
	}

	if cfg.GetForgejoURL() != "https://file.example.com" {
		t.Errorf("GetForgejoURL() = %v, want https://file.example.com", cfg.GetForgejoURL())
	}
	if cfg.GetForgejoToken() != "file-token" {
		t.Errorf("GetForgejoToken() = %v, want file-token", cfg.GetForgejoToken())
	}
}

func TestEnvOnlyConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "nonexistent.yaml")

	t.Setenv("FORGEJO_URL", "https://env.example.com")
	t.Setenv("FORGEJO_TOKEN", "env-token")

	injector := do.New()
	do.ProvideValue(injector, configPath)
	do.Provide(injector, provideServiceWithPath)

	cfg, err := do.Invoke[ConfigService](injector)
	if err != nil {
		t.Fatalf("failed to create config service: %v", err)
	}

	if cfg.GetForgejoURL() != "https://env.example.com" {
		t.Errorf("GetForgejoURL() = %v, want https://env.example.com", cfg.GetForgejoURL())
	}
	if cfg.GetForgejoToken() != "env-token" {
		t.Errorf("GetForgejoToken() = %v, want env-token", cfg.GetForgejoToken())
	}
}

func TestMissingBothSources(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "nonexistent.yaml")

	t.Setenv("FORGEJO_URL", "")
	t.Setenv("FORGEJO_TOKEN", "")

	injector := do.New()
	do.ProvideValue(injector, configPath)
	do.Provide(injector, provideServiceWithPath)

	_, err := do.Invoke[ConfigService](injector)
	if err == nil {
		t.Fatal("expected error when no config available")
	}
	if !errors.Is(err, ErrNoConfig) {
		t.Errorf("expected ErrNoConfig, got: %v", err)
	}
}

// TestProvideServiceUsesDIConfigPath asserts that ProvideService (the exported
// production entry) passes the injector through so the bootstrap's config-path
// override (do.ProvideValue, sourced from the --config flag / FORGEJO_CONFIG
// env) is honored (ADR 0008).
func TestProvideServiceUsesDIConfigPath(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	content := `url: https://di.example.com
token: di-token
`
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}
	t.Setenv("FORGEJO_URL", "")
	t.Setenv("FORGEJO_TOKEN", "")

	injector := do.New()
	do.ProvideValue(injector, configPath)
	do.Provide(injector, ProvideService) // exported entry — must thread the injector

	cfg, err := do.Invoke[ConfigService](injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}
	if got := cfg.GetForgejoURL(); got != "https://di.example.com" {
		t.Errorf("GetForgejoURL() = %v, want the DI-overridden path's url", got)
	}
}

func provideServiceWithFile(t *testing.T, content string) (ConfigService, error) {
	t.Helper()
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	t.Setenv("FORGEJO_URL", "")
	t.Setenv("FORGEJO_TOKEN", "")

	injector := do.New()
	do.ProvideValue(injector, configPath)
	do.Provide(injector, provideServiceWithPath)
	return do.Invoke[ConfigService](injector)
}

func TestFileTokenGopassDirective(t *testing.T) {
	var gotArgs []string
	stubRunGopass(t, func(args []string) (string, error) {
		gotArgs = args
		return "resolved-gopass-token", nil
	})

	cfg, err := provideServiceWithFile(t, "url: https://file.example.com\ntoken: !gopass show -o gruppe/eintrag\n")
	if err != nil {
		t.Fatalf("provideServiceWithPath() error = %v", err)
	}
	if got := cfg.GetForgejoToken(); got != "resolved-gopass-token" {
		t.Errorf("GetForgejoToken() = %q, want the resolved gopass secret", got)
	}
	if len(gotArgs) != 3 || gotArgs[2] != "gruppe/eintrag" {
		t.Errorf("runGopass args = %v, want the directive arguments", gotArgs)
	}
}

func TestEnvTokenOverridesGopassDirective(t *testing.T) {
	stubRunGopass(t, func(args []string) (string, error) {
		t.Fatal("runGopass must not be spawned when FORGEJO_TOKEN overrides the file")
		return "", nil
	})

	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	content := "url: https://file.example.com\ntoken: !gopass show -o gruppe/eintrag\n"
	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	t.Setenv("FORGEJO_URL", "")
	t.Setenv("FORGEJO_TOKEN", "env-token")

	injector := do.New()
	do.ProvideValue(injector, configPath)
	do.Provide(injector, provideServiceWithPath)
	cfg, err := do.Invoke[ConfigService](injector)
	if err != nil {
		t.Fatalf("provideServiceWithPath() error = %v", err)
	}
	if got := cfg.GetForgejoToken(); got != "env-token" {
		t.Errorf("GetForgejoToken() = %q, want env-token", got)
	}
}

func TestGopassDirectiveFailureSurfaces(t *testing.T) {
	stubRunGopass(t, func(args []string) (string, error) {
		return "", errors.New("exit status 1: entry not found")
	})

	_, err := provideServiceWithFile(t, "url: https://file.example.com\ntoken: !gopass show -o gruppe/eintrag\n")
	if err == nil {
		t.Fatal("provideServiceWithPath() should fail when gopass cannot resolve the token")
	}
	if !strings.Contains(err.Error(), "resolving file config token") {
		t.Errorf("error = %v, want resolution context", err)
	}
}
