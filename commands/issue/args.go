package issue

// Per-package constants for issue command string literals.
// These are extracted from repeated string literals flagged by goconst
// (ADR 0002). Foundation constants (State*, Field*, Comment, List, Main)
// are imported from internal/constants and internal/output.
const (

	// Verb flags for subcommands.
	Set = "set"
	Add = "add"

	// Field keys and identifiers.
	Action  = "action"
	Issue   = "issue"
	Label   = "label"
	Bulk    = "bulk"
	Deps    = "deps"
	Message = "message"
	Pin     = "pin"
	Ready   = "ready"
	Reopen  = "reopen"
)
