// Package auth provides authentication services for the forgejo-cli application.
package auth

import (
	"fmt"
	"net/url"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/samber/do/v2"
)

// AuthService defines the interface for authentication operations.
type AuthService interface {
	// Login validates credentials and saves to config file.
	// Returns the authenticated username on success.
	Login(forgejoURL, token string) (username string, err error)
	// Logout removes the config file (and optionally the directory)
	Logout(purge bool) error
}

// authImpl is the private implementation of AuthService.
type authImpl struct {
	configPath string
}

// Ensure authImpl implements AuthService at compile time
var _ AuthService = (*authImpl)(nil)

// ProvideService creates and returns an AuthService instance. The config path is
// resolved via config.ResolveConfigPath so login/logout honor the --config flag /
// FORGEJO_CONFIG env override (same path ConfigService reads) — ADR 0008.
func ProvideService(injector do.Injector) (AuthService, error) {
	configPath, err := config.ResolveConfigPath(injector)
	if err != nil {
		return nil, fmt.Errorf("getting config path: %w", err)
	}

	return &authImpl{
		configPath: configPath,
	}, nil
}

// Login validates credentials and saves to config file.
func (p *authImpl) Login(forgejoURL, token string) (string, error) {
	if _, err := url.Parse(forgejoURL); err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}

	client, err := forgejo_sdk.NewClient(
		forgejoURL,
		forgejo_sdk.SetToken(token),
	)
	if err != nil {
		return "", fmt.Errorf("creating client: %w", err)
	}

	user, _, err := client.GetMyUserInfo()
	if err != nil {
		return "", fmt.Errorf("authentication failed: invalid token or URL")
	}

	cfg := &config.FileConfig{
		URL:   forgejoURL,
		Token: token,
	}

	if err := config.SaveFileConfig(p.configPath, cfg); err != nil {
		return "", fmt.Errorf("saving config: %w", err)
	}

	return user.UserName, nil
}

// Logout removes the config file.
func (p *authImpl) Logout(purge bool) error {
	if purge {
		return config.DeleteConfigDir(p.configPath)
	}
	return config.DeleteFileConfig(p.configPath)
}
