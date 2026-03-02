// Package shared provides common utilities for forgejo-cli commands.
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
