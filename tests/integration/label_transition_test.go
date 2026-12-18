//go:build integration

// Package integration provides integration tests for forgejo-cli.
package integration

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLabelTransitionGuards drives the label-action flag rules (#160) against
// a real Forgejo: --from/--to belong together, a transition may carry extra
// --add/--remove labels in one replacement, and a transition whose --from is
// not on the issue fails without changing anything. State is read back from
// the server API (ground truth), not from CLI output.
func TestLabelTransitionGuards(t *testing.T) {
	forgejoURL := os.Getenv("FORGEJO_URL")
	forgejoToken := os.Getenv("FORGEJO_TOKEN")
	forgejoOwner := os.Getenv("FORGEJO_OWNER")
	if forgejoURL == "" || forgejoToken == "" || forgejoOwner == "" {
		t.Skip("FORGEJO_URL, FORGEJO_TOKEN, and FORGEJO_OWNER required for integration tests")
	}

	fixture, err := NewTestFixture(t)
	require.NoError(t, err, "Failed to create test fixture")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	repoName := GenerateRepoName("label-transition")
	_, err = fixture.CreateRepoWithCleanup(ctx, repoName)
	require.NoError(t, err, "Failed to create test repository")

	out, err := fixture.Run(ctx, "issue", "create", "--title", "transition-me", "--body", "label transition guards (#160)")
	require.NoError(t, err, "issue create should not return an error")
	created := fixture.AssertIssueCreated(out, "transition-me")
	owner, repo, num := fixture.Owner(), fixture.RepoName(), created.Num

	label := func(args ...string) (string, error) {
		return fixture.Run(ctx, append([]string{"issue", "label", fmt.Sprintf("%d", num)}, args...)...)
	}
	issueLabels := func() []string {
		return getIssueLabelNames(t, ctx, owner, repo, num)
	}

	// Baseline: one state label on the issue.
	_, err = label("--set", "priority")
	require.NoError(t, err, "Failed to set the baseline label")
	require.Equal(t, []string{"priority"}, issueLabels())

	t.Run("--to without --from exits 1", func(t *testing.T) {
		_, err := label("--to", "ready")
		require.ErrorContains(t, err, "--from is required when using --to")
		assert.Equal(t, []string{"priority"}, issueLabels())
	})

	t.Run("--set next to --from/--to exits 1", func(t *testing.T) {
		_, err := label("--set", "bug", "--from", "priority", "--to", "ready")
		require.ErrorContains(t, err, "cannot use --set together with --from, --to")
		assert.Equal(t, []string{"priority"}, issueLabels())
	})

	t.Run("--add naming --from exits 1", func(t *testing.T) {
		_, err := label("--from", "priority", "--to", "ready", "--add", "PRIORITY")
		require.ErrorContains(t, err, "--add must not contain the --from label")
		assert.Equal(t, []string{"priority"}, issueLabels())
	})

	t.Run("--from not on the issue changes nothing (#160)", func(t *testing.T) {
		out, err := label("--from", "review", "--to", "ready")
		require.Error(t, err, "a transition whose --from is missing must fail")
		assert.Contains(t, out+err.Error(), "is not on issue")
		assert.Equal(t, []string{"priority"}, issueLabels(), "a failed transition must not touch the labels")
	})

	t.Run("transition carries extra --add and --remove in one call", func(t *testing.T) {
		out, err := label("--from", "priority", "--to", "ready", "--add", "bug,documentation", "--remove", "documentation")
		require.NoError(t, err, "transition with extra labels should succeed")
		resp := fixture.AssertSuccess(out)
		assert.Equal(t, "transition", resp.Action)
		assert.ElementsMatch(t, []string{"ready", "bug"}, resp.Labels)
		assert.ElementsMatch(t, []string{"ready", "bug"}, issueLabels())
	})

	t.Run("repeating the transition fails once --from is gone", func(t *testing.T) {
		_, err := label("--from", "priority", "--to", "ready")
		require.Error(t, err, "an already-applied transition must fail instead of reporting success")
		assert.ElementsMatch(t, []string{"ready", "bug"}, issueLabels())
	})
}
