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

// ProvideService creates and returns a ConfigService instance.
func ProvideService(_ do.Injector) (ConfigService, error) {
	return provideServiceWithPath(nil)
}

// provideServiceWithPath creates a ConfigService with a custom config path (for testing).
func provideServiceWithPath(injector do.Injector) (ConfigService, error) {
	cfg := &configImpl{
		file: &fileConfig{},
	}

	configPath, err := getConfigPath()
	if err != nil {
		return nil, fmt.Errorf("getting config path: %w", err)
	}

	// Check if a custom path was provided via DI
	if injector != nil {
		if customPath, err := do.Invoke[string](injector); err == nil && customPath != "" {
			configPath = customPath
		}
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
		return "text"
	}
	return p.env.Output.Format
}

// IsHintsEnabled returns whether hints should be displayed.
func (p *configImpl) IsHintsEnabled() bool {
	return !p.env.Output.NoHints
}
