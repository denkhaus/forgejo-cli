//go:build integration

// Package integration provides integration tests for forgejo-cli.
package integration

import (
	"encoding/json"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/shared"
)

// ErrorResponse matches CLI error output.
type ErrorResponse struct {
	Error string `json:"error"`
}

// BranchResponse matches CLI branch command output.
type BranchResponse struct {
	Name string `json:"name"`
}

// IssueCreateResponse matches SDK issue create output (uses "number" field).
type IssueCreateResponse struct {
	Number int64  `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Body   string `json:"body"`
}

// PRCreateResponse matches SDK PR create output (uses "number" field).
type PRCreateResponse struct {
	Number    int64    `json:"number"`
	Title     string   `json:"title"`
	State     string   `json:"state"`
	Body      string   `json:"body"`
	Mergeable bool     `json:"mergeable"`
	Labels    []string `json:"labels"`
}

// RepoResponse matches CLI repo output.
type RepoResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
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
