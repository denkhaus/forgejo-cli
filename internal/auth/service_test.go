package auth

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/samber/do/v2"
)

func TestLoginInvalidURL(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	injector := do.New()
	do.ProvideValue(injector, configPath)
	do.Provide(injector, provideServiceWithConfigPath)

	authSvc, _ := do.Invoke[AuthService](injector)

	_, err := authSvc.Login("not-a-valid-url", "token")
	if err == nil {
		t.Fatal("Login() should fail with invalid URL")
	}
}

func TestLogout(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	cfg := &config.FileConfig{
		URL:   "https://test.com",
		Token: "test-token",
	}
	if err := config.SaveFileConfig(configPath, cfg); err != nil {
		t.Fatalf("failed to create test config: %v", err)
	}

	injector := do.New()
	do.ProvideValue(injector, configPath)
	do.Provide(injector, provideServiceWithConfigPath)

	authSvc, _ := do.Invoke[AuthService](injector)

	err := authSvc.Logout(false)
	if err != nil {
		t.Fatalf("Logout() error = %v", err)
	}

	if _, err := os.Stat(configPath); !os.IsNotExist(err) {
		t.Error("Logout() did not remove config file")
	}
}

func TestLogoutPurge(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	configDir := filepath.Dir(configPath)

	cfg := &config.FileConfig{
		URL:   "https://test.com",
		Token: "test-token",
	}
	if err := config.SaveFileConfig(configPath, cfg); err != nil {
		t.Fatalf("failed to create test config: %v", err)
	}

	injector := do.New()
	do.ProvideValue(injector, configPath)
	do.Provide(injector, provideServiceWithConfigPath)

	authSvc, _ := do.Invoke[AuthService](injector)

	err := authSvc.Logout(true)
	if err != nil {
		t.Fatalf("Logout(true) error = %v", err)
	}

	if _, err := os.Stat(configDir); !os.IsNotExist(err) {
		t.Error("Logout(true) did not remove config directory")
	}
}

func provideServiceWithConfigPath(injector do.Injector) (AuthService, error) {
	configPath, err := do.Invoke[string](injector)
	if err != nil {
		return nil, err
	}
	return &authImpl{configPath: configPath}, nil
}

func TestProvideServiceUsesDIConfigPath(t *testing.T) {
	// auth.ProvideService (the real entry, not the test helper) must resolve the
	// config path via config.ResolveConfigPath so login/logout honor the DI
	// override (--config / FORGEJO_CONFIG registered by the bootstrap) — ADR 0008.
	injector := do.New()
	customPath := filepath.Join(t.TempDir(), "auth-config.yaml")
	do.ProvideValue(injector, customPath)
	do.Provide(injector, ProvideService)

	svc, err := do.Invoke[AuthService](injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}
	impl, ok := svc.(*authImpl)
	if !ok {
		t.Fatalf("expected *authImpl, got %T", svc)
	}
	if impl.configPath != customPath {
		t.Errorf("configPath = %v, want override %v", impl.configPath, customPath)
	}
}
