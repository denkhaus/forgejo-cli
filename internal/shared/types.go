// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"

// Dependencies holds issue dependency information.
type Dependencies struct {
	BlockedBy []int64 `json:"blocked_by"`
	Blocking  []int64 `json:"blocking"`
}

// IssueDetailed holds an issue with optional comments and dependencies.
type IssueDetailed struct {
	Issue        *models.Issue     `json:"issue"`
	Comments     []*models.Comment `json:"comments,omitempty"`
	Dependencies *Dependencies     `json:"dependencies,omitempty"`
}

// PRDetailed holds a pull request with optional related data.
type PRDetailed struct {
	PullRequest *models.PullRequest   `json:"pr"`
	Commits     []*models.Commit      `json:"commits,omitempty"`
	Files       []*models.ChangedFile `json:"files,omitempty"`
	Comments    []*models.Comment     `json:"comments,omitempty"`
	Reviews     []*models.PullReview  `json:"reviews,omitempty"`
}

// ReviewSummary aggregates review state for a PR.
type ReviewSummary struct {
	Approved         int `json:"approved"`
	ChangesRequested int `json:"changes_requested"`
	Pending          int `json:"pending"`
	Total            int `json:"total"`
	// OverallState is the combined state: "approved", "changes_requested", "pending", or "no_reviews"
	OverallState string `json:"overall_state"`
}
