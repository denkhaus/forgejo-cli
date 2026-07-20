package pr

// Review submission state constants (ADR 0002). These are the user-facing
// verbs for submitting a pull request review, mapping to Forgejo SDK states.
const (
	// Approve is the "approve" review state verb.
	Approve = "approve"
	// Approved is the "approved" alias some users type for the approve verb.
	Approved = "approved"
	// RequestChanges is the "request-changes" review state verb.
	RequestChanges = "request-changes"
	// RequestChangesSnake is the snake_case "request_changes" alias.
	RequestChangesSnake = "request_changes"
)
