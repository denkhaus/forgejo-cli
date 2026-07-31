package config

// Package-internal constants for string literals used within the config package.
// These are unexported to avoid leaking implementation details outside the package.

const (
	// DefaultOutputFormat is the default output format when OUTPUT_FORMAT is unset.
	// "json" matches the output package's FormatJSON — the effective default the
	// output service renders (ADR 0008).
	DefaultOutputFormat = "json"
)
