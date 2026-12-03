// Package config provides configuration management for the forgejo-cli application.
package config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
	"github.com/samber/do/v2"
)

// forgejoConfig holds Forgejo environment variables (FORGEJO_* prefix)
type forgejoConfig struct {
	URL   string `envconfig:"URL"`
	Token string `envconfig:"TOKEN"`
}

// outputConfig holds output-related environment variables (OUTPUT_* prefix)
type outputConfig struct {
	Format  string `envconfig:"FORMAT"`
	NoHints bool   `envconfig:"NO_HINTS"`
}

// envConfig holds all environment-based configuration
type envConfig struct {
	Forgejo forgejoConfig `envconfig:"FORGEJO"`
	Output  outputConfig  `envconfig:"OUTPUT"`
}

// ConfigService defines the interface for application configuration.
type ConfigService interface {
	GetForgejoURL() string
	GetForgejoToken() string
	GetOutputFormat() string
	IsHintsEnabled() bool
}

// configImpl is the private implementation of ConfigService.
type configImpl struct {
	env  envConfig
	file *fileConfig
}

// Ensure configImpl implements ConfigService at compile time
var _ ConfigService = (*configImpl)(nil)

// ProvideService creates and returns a ConfigService instance. The injector is
// passed through so provideServiceWithPath can pick up a config-path override
// registered by the bootstrap (the --config flag / FORGEJO_CONFIG env) — ADR 0008.
func ProvideService(injector do.Injector) (ConfigService, error) {
	return provideServiceWithPath(injector)
}

// ResolveConfigPath returns the config-file path, honoring a DI-registered override
// (the --config flag / FORGEJO_CONFIG env, provided by the bootstrap) before
// falling back to the default UserConfigDir location. Shared by ConfigService
// (reads) and auth (login/logout writes) so both target the same file (ADR 0008).
func ResolveConfigPath(injector do.Injector) (string, error) {
	if injector != nil {
		if customPath, err := do.Invoke[string](injector); err == nil && customPath != "" {
			return customPath, nil
		}
	}
	return getConfigPath()
}

// provideServiceWithPath creates a ConfigService, resolving its config path via
// ResolveConfigPath (DI override else default).
func provideServiceWithPath(injector do.Injector) (ConfigService, error) {
	cfg := &configImpl{
		file: &fileConfig{},
	}

	configPath, err := ResolveConfigPath(injector)
	if err != nil {
		return nil, fmt.Errorf("getting config path: %w", err)
	}

	// 1. Load file config (if exists)
	fileCfg, err := loadFileConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("loading file config: %w", err)
	}
	cfg.file = fileCfg

	// 2. Load env config (overrides file)
	if err := envconfig.Process("", &cfg.env); err != nil {
		return nil, fmt.Errorf("processing env config: %w", err)
	}

	// 2b. Resolve gopass-backed tokens from the file. Skipped when the
	// environment provides FORGEJO_TOKEN: the env override wins and gopass is
	// never spawned.
	if cfg.env.Forgejo.Token == "" {
		token, err := resolveFileToken(cfg.file.Token)
		if err != nil {
			return nil, fmt.Errorf("resolving file config token: %w", err)
		}
		cfg.file.Token = token
	}

	// 3. Validate: at least one source provides credentials
	if cfg.GetForgejoURL() == "" || cfg.GetForgejoToken() == "" {
		return nil, ErrNoConfig
	}

	return cfg, nil
}

// GetForgejoURL returns the Forgejo server URL.
// Environment variable takes precedence over file config.
func (p *configImpl) GetForgejoURL() string {
	if p.env.Forgejo.URL != "" {
		return p.env.Forgejo.URL
	}
	return p.file.URL
}

// GetForgejoToken returns the Forgejo API token.
// Environment variable takes precedence over file config.
func (p *configImpl) GetForgejoToken() string {
	if p.env.Forgejo.Token != "" {
		return p.env.Forgejo.Token
	}
	return p.file.Token
}

// GetOutputFormat returns the default output format.
func (p *configImpl) GetOutputFormat() string {
	if p.env.Output.Format == "" {
		return DefaultOutputFormat
	}
	return p.env.Output.Format
}

// IsHintsEnabled returns whether hints should be displayed.
func (p *configImpl) IsHintsEnabled() bool {
	return !p.env.Output.NoHints
}
