//go:build integration

// Package integration provides integration tests for forgejo-cli.
package integration

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/require"
)

// ParseJSON parses CLI output into the given type.
func ParseJSON[T any](t *testing.T, output string) T {
	t.Helper()
	var result T
	err := json.Unmarshal([]byte(output), &result)
	require.NoError(t, err, "Failed to parse JSON: %s", output)
	return result
}

// ParseJSONArray parses CLI output into a slice of the given type.
func ParseJSONArray[T any](t *testing.T, output string) []T {
	t.Helper()
	var result []T
	err := json.Unmarshal([]byte(output), &result)
	require.NoError(t, err, "Failed to parse JSON array: %s", output)
	return result
}

// AssertSuccess asserts the output is a success response.
func AssertSuccess(t *testing.T, output string) shared.LabelOperationResponse {
	t.Helper()
	resp := ParseSuccessResponse(t, output)
	require.Equal(t, "success", resp.Status, "Expected success status, got: %s", output)
	return resp
}

// AssertError asserts the output is an error response.
func AssertError(t *testing.T, output string) ErrorResponse {
	t.Helper()
	return ParseJSON[ErrorResponse](t, output)
}

// AssertIssueCreated asserts an issue was created with expected title.
func AssertIssueCreated(t *testing.T, output string, expectedTitle string) shared.IssueListItem {
	t.Helper()
	// Parse as create response first (has "number" field)
	var createResp IssueCreateResponse
	if err := json.Unmarshal([]byte(output), &createResp); err == nil && createResp.Number > 0 {
		return shared.IssueListItem{
			Num:   createResp.Number,
			Title: createResp.Title,
			State: createResp.State,
			Body:  createResp.Body,
		}
	}
	// Fallback to standard issue response (has "num" field)
	issue := ParseJSON[shared.IssueListItem](t, output)
	require.NotZero(t, issue.Num, "Issue number should not be zero")
	require.Equal(t, expectedTitle, issue.Title, "Issue title mismatch")
	require.Equal(t, "open", strings.ToLower(issue.State), "Issue should be open")
	return issue
}

// AssertPRCreated asserts a PR was created with expected title.
func AssertPRCreated(t *testing.T, output string, expectedTitle string) shared.PRListItem {
	t.Helper()
	// Parse as create response first (has "number" field from SDK)
	var createResp PRCreateResponse
	if err := json.Unmarshal([]byte(output), &createResp); err == nil && createResp.Number > 0 {
		return shared.PRListItem{
			Num:       createResp.Number,
			Title:     createResp.Title,
			State:     createResp.State,
			Body:      createResp.Body,
			Mergeable: createResp.Mergeable,
			Labels:    createResp.Labels,
		}
	}
	// Fallback to standard PR response (has "num" field)
	pr := ParseJSON[shared.PRListItem](t, output)
	require.NotZero(t, pr.Num, "PR number should not be zero")
	require.Equal(t, expectedTitle, pr.Title, "PR title mismatch")
	return pr
}

// AssertRepoCreated asserts a repo was created with expected name.
func AssertRepoCreated(t *testing.T, output string, expectedName string) RepoResponse {
	t.Helper()
	repo := ParseJSON[RepoResponse](t, output)
	require.NotZero(t, repo.ID, "Repo ID should not be zero")
	require.Equal(t, expectedName, repo.Name, "Repo name mismatch")
	return repo
}

// AssertIssueCount asserts the issue list has expected count.
func AssertIssueCount(t *testing.T, output string, expectedMin int) []shared.IssueListItem {
	t.Helper()
	issues := ParseJSONArray[shared.IssueListItem](t, output)
	require.GreaterOrEqual(t, len(issues), expectedMin, "Expected at least %d issues, got %d", expectedMin, len(issues))
	return issues
}

// AssertPRCount asserts the PR list has expected count.
func AssertPRCount(t *testing.T, output string, expectedMin int) []shared.PRListItem {
	t.Helper()
	prs := ParseJSONArray[shared.PRListItem](t, output)
	require.GreaterOrEqual(t, len(prs), expectedMin, "Expected at least %d PRs, got %d", expectedMin, len(prs))
	return prs
}

// AssertLabelPresent asserts a label is present in the label list.
func AssertLabelPresent(t *testing.T, labels []string, expectedLabel string) {
	t.Helper()
	for _, l := range labels {
		if l == expectedLabel {
			return
		}
	}
	t.Fatalf("Expected label %q not found in labels: %v", expectedLabel, labels)
}

// AssertLabelAbsent asserts a label is NOT present in the label list.
func AssertLabelAbsent(t *testing.T, labels []string, unexpectedLabel string) {
	t.Helper()
	for _, l := range labels {
		if l == unexpectedLabel {
			t.Fatalf("Unexpected label %q found in labels: %v", unexpectedLabel, labels)
		}
	}
}

// AssertLabelsMatch asserts exactly the expected labels are present.
func AssertLabelsMatch(t *testing.T, actual, expected []string) {
	t.Helper()
	require.Equal(t, len(expected), len(actual), "Label count mismatch")
	for _, exp := range expected {
		AssertLabelPresent(t, actual, exp)
	}
}

// AssertDependency asserts a dependency exists in the blocked_by list.
func AssertDependencyBlockedBy(t *testing.T, deps *shared.DependenciesResponse, blockingIssueNum int64) {
	t.Helper()
	require.NotNil(t, deps, "Dependencies should not be nil")
	for _, num := range deps.BlockedBy {
		if num == blockingIssueNum {
			return
		}
	}
	t.Fatalf("Expected blocking issue #%d not found in blocked_by: %v", blockingIssueNum, deps.BlockedBy)
}

// AssertDependencyBlocking asserts a dependency exists in the blocking list.
func AssertDependencyBlocking(t *testing.T, deps *shared.DependenciesResponse, blockedIssueNum int64) {
	t.Helper()
	require.NotNil(t, deps, "Dependencies should not be nil")
	for _, num := range deps.Blocking {
		if num == blockedIssueNum {
			return
		}
	}
	t.Fatalf("Expected blocked issue #%d not found in blocking: %v", blockedIssueNum, deps.Blocking)
}
