// Package config provides configuration management for the forgejo-cli application.
package config

import (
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

// ConfigService defines the interface for application configuration.
type ConfigService interface {
	// Forgejo configuration
	GetForgejoURL() string
	GetForgejoToken() string

	// Output configuration
	GetOutputFormat() string
	IsHintsEnabled() bool
}

// configImpl is the private implementation of ConfigService.
// IMPORTANT: Implementation MUST be private
type configImpl struct {
	// Forgejo subconfig - loads FORGEJO_* prefixed environment variables
	Forgejo forgejoConfig `envconfig:"FORGEJO"`

	// Output subconfig - loads OUTPUT_* prefixed environment variables
	Output outputConfig `envconfig:"OUTPUT"`
}

// Ensure configImpl implements ConfigService at compile time
var _ ConfigService = (*configImpl)(nil)

// ProvideService creates and returns a ConfigService instance.
// This follows the DI pattern with the standard constructor signature.
func ProvideService(injector do.Injector) (ConfigService, error) {
	cfg := &configImpl{}
	if err := envconfig.Process("", cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// GetForgejoURL returns the Forgejo server URL.
func (p *configImpl) GetForgejoURL() string {
	return p.Forgejo.URL
}

// GetForgejoToken returns the Forgejo API token.
func (p *configImpl) GetForgejoToken() string {
	return p.Forgejo.Token
}

// GetOutputFormat returns the default output format.
// Defaults to "text" if not set.
func (p *configImpl) GetOutputFormat() string {
	if p.Output.Format == "" {
		return "text"
	}
	return p.Output.Format
}

// IsHintsEnabled returns whether hints should be displayed.
// Defaults to true (hints enabled).
func (p *configImpl) IsHintsEnabled() bool {
	return !p.Output.NoHints
}
