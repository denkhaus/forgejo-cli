package constants

// Cross-package identifier constants: short string literals — subcommand
// verbs and the default branch name — used verbatim across three or more
// packages. Kept here so callers share one source of truth instead of
// repeating the literal; see ADR 0002.
//
// State values "open"/"closed" live in state.go (StateOpen/StateClosed);
// reuse those for any state-value literal rather than adding here.
const (
	// Comment is the "comment" subcommand/verb (issue, pr, shared).
	Comment = "comment"
	// List is the "list" subcommand verb (org, repo, shared).
	List = "list"
	// Main is the default git branch name "main".
	Main = "main"
	// View is the "view" subcommand verb used across many command groups.
	View = "view"
)
