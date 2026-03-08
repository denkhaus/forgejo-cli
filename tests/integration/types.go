//go:build integration

// Package integration provides integration tests for forgejo-cli.
package integration

import (
	"encoding/json"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/shared"
)

// IssueCreateResponse matches CLI output for issue create command (raw SDK format).
// This type is specific to the create command and uses "number" field from SDK.
type IssueCreateResponse struct {
	Number int64  `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Body   string `json:"body,omitempty"`
}

// PRCreateResponse matches CLI output for PR create command (raw SDK format).
// This type is specific to the create command and uses "number" field from SDK.
type PRCreateResponse struct {
	Number     int64    `json:"number"`
	Title      string   `json:"title"`
	State      string   `json:"state"`
	Body       string   `json:"body,omitempty"`
	Mergeable  bool     `json:"mergeable,omitempty"`
	HasMerged  bool     `json:"merged,omitempty"`
	Labels     []string `json:"labels,omitempty"`
	BaseBranch string   `json:"base_branch,omitempty"`
	HeadBranch string   `json:"head_branch,omitempty"`
}

// RepoResponse matches CLI output for repo commands.
type RepoResponse struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Owner    *struct {
		Login string `json:"login"`
	} `json:"owner,omitempty"`
}

// BranchResponse matches CLI output for branch commands.
type BranchResponse struct {
	Name      string `json:"name"`
	CommitID  string `json:"commit_id,omitempty"`
	Protected bool   `json:"protected,omitempty"`
}

// ErrorResponse matches CLI error output.
type ErrorResponse struct {
	Error string `json:"error"`
}

// ParseSuccessResponse parses a single or array of success response.
func ParseSuccessResponse(t *testing.T, output string) shared.LabelOperationResponse {
	t.Helper()

	// Try parsing as array first
	var arr []shared.LabelOperationResponse
	if err := json.Unmarshal([]byte(output), &arr); err == nil {
		if len(arr) == 1 {
			return arr[0]
		}
	}

	// Fall back to single object
	var single shared.LabelOperationResponse
	if err := json.Unmarshal([]byte(output), &single); err != nil {
		t.Fatalf("Failed to parse success response: %v, output: %s", err, output)
	}

	return single
}
