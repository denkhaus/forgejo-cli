// Package config provides configuration management for the forgejo-cli application.
package config

import "errors"

// Config-related errors
var (
	// ErrNoConfig is returned when no configuration is available from any source.
	ErrNoConfig = errors.New("no configuration found: set FORGEJO_URL and FORGEJO_TOKEN or run 'forgejo login'")
)
