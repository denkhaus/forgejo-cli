//go:build integration

// Package integration provides integration tests for forgejo-cli.
package integration

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestIssueCommentList verifies `issue comment list` end-to-end against a real
// Forgejo (#80): add a comment, then list it back — for both an issue and a PR.
// PRs share the /issues/{index}/comments endpoint, so the same command lists PR
// comments; that case guards the shared-endpoint behavior explicitly.
func TestIssueCommentList(t *testing.T) {
	if os.Getenv("FORGEJO_URL") == "" || os.Getenv("FORGEJO_TOKEN") == "" || os.Getenv("FORGEJO_OWNER") == "" {
		t.Skip("FORGEJO_URL, FORGEJO_TOKEN, and FORGEJO_OWNER required for integration tests")
	}

	fixture, err := NewTestFixture(t)
	require.NoError(t, err, "Failed to create test fixture")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	repoName := GenerateRepoName("issue-comment-list")
	_, err = fixture.CreateRepoWithCleanup(ctx, repoName)
	require.NoError(t, err, "Failed to create test repository")

	// --- Issue case ---
	out, err := fixture.Run(ctx, "issue", "create", "--title", "list-comments", "--body", "issue body")
	require.NoError(t, err, "issue create should not return an error")
	issue := fixture.AssertIssueCreated(out, "list-comments")

	const issueComment = "issue comment via cli"
	_, err = fixture.Run(ctx, "issue", "comment", "add", fmt.Sprintf("%d", issue.Num), "--body", issueComment)
	require.NoError(t, err, "issue comment add should not return an error")

	out, err = fixture.Run(ctx, "issue", "comment", "list", fmt.Sprintf("%d", issue.Num))
	require.NoError(t, err, "issue comment list should not return an error")
	require.Contains(t, out, issueComment, "issue comment list should include the added comment")

	// --- PR case (shares the /issues/{index}/comments endpoint) ---
	head := "pr-comment-list"
	_, err = fixture.Run(ctx, "branch", "create", head)
	require.NoError(t, err, "Failed to create head branch")
	out, err = fixture.Run(ctx, "pr", "create", "--title", "pr-list-comments", "--body", "pr body", "--head", head, "--base", "main")
	require.NoError(t, err, "pr create should not return an error")
	pr := AssertPRCreated(t, out, "pr-list-comments")

	const prComment = "pr comment via cli"
	_, err = fixture.Run(ctx, "issue", "comment", "add", fmt.Sprintf("%d", pr.Num), "--body", prComment)
	require.NoError(t, err, "issue comment add on a PR should not return an error")

	out, err = fixture.Run(ctx, "issue", "comment", "list", fmt.Sprintf("%d", pr.Num))
	require.NoError(t, err, "issue comment list on a PR should not return an error")
	require.Contains(t, out, prComment, "issue comment list should include the PR comment (shared endpoint)")
}
