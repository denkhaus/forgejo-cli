package shared

// Package-internal constants for string literals used within the shared package.
// These are unexported to avoid leaking implementation details outside the package.

const (
	// Close is the "close" command/verb used in ParseCommandContext.
	Close = "close"
	// Merge is the "merge" command/verb used in ParseCommandContext.
	Merge = "merge"
	// Resource is the generic resource type used in error messages.
	Resource = "resource"
	// Repo is the "repo" shorthand used in repository references.
	Repo = "repo"
)
