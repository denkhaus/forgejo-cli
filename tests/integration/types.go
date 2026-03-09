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
