package pr

// CLI ArgsUsage placeholder constants (ADR 0002). These are the argument
// descriptions shown to users in help text for the pr command group.
const (
	// ArgsPrNumber is the pull request number placeholder used in ArgsUsage.
	// NewTitle is the new title placeholder used in update command.
	NewTitle = "New title"

	// Subcommand names.
	Commits = "commits"
	Dismiss = "dismiss"
	Files   = "files"
	Label   = "label"
	Merge   = "merge"
	Pr      = "pr"
	Request = "request"
	Review  = "review"
	Reviews = "reviews"
)
