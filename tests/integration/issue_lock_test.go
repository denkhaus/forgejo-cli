//go:build integration

// Package integration provides integration tests for forgejo-cli.
package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIssueLockUnlock verifies `issue lock` / `issue unlock` end-to-end against
// the live (ephemeral) Forgejo, including the server semantics surfaced per the
// SDK-17.0.2 adoption: a lock without a reason is rejected (422 — gated
// client-side by the required flag) and re-locking a locked issue fails with
// 409. The issue's locked state is verified against the server API (ground
// truth), not CLI output.
//
// The lock API is server-side 17+ (the 15.0.3 integration baseline has no
// /issues/{index}/lock route — it 404s at the router): skipped there, same as
// the dispatch-unavailable skips in the actions tests.
func TestIssueLockUnlock(t *testing.T) {
	forgejoURL := os.Getenv("FORGEJO_URL")
	forgejoToken := os.Getenv("FORGEJO_TOKEN")
	if forgejoURL == "" || forgejoToken == "" {
		t.Skip("FORGEJO_URL and FORGEJO_TOKEN required for integration tests")
	}
	if !serverHasLockAPI(t, forgejoURL) {
		t.Skipf("issue lock API unavailable on this instance (needs Forgejo 17+)")
	}

	fixture, err := NewTestFixture(t)
	require.NoError(t, err, "Failed to create test fixture")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	repoName := GenerateRepoName("issue-lock")
	_, err = fixture.CreateRepoWithCleanup(ctx, repoName)
	require.NoError(t, err, "Failed to create test repository")

	owner := fixture.Owner()
	repoRef := owner + "/" + repoName

	// create an issue to work on
	out, err := fixture.Run(ctx, "issue", "create", "--title", "lock-me", "--body", "lock/unlock integration test")
	require.NoError(t, err, "issue create should not return an error")
	created := fixture.AssertIssueCreated(out, "lock-me")
	num := created.Num

	issueLocked := func() bool {
		apiURL := fmt.Sprintf("%s/api/v1/repos/%s/issues/%d", forgejoURL, repoRef, num)
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
		req.Header.Set("Authorization", "token "+forgejoToken)
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		var issue struct {
			// the Forgejo API exposes the lock state as is_locked (not locked)
			IsLocked bool `json:"is_locked"`
		}
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&issue))
		return issue.IsLocked
	}

	require.False(t, issueLocked(), "fresh issue must not be locked")

	// the server requires a lock reason; the CLI gates it client-side
	_, err = fixture.Run(ctx, "issue", "lock", fmt.Sprintf("%d", num), "--repo", repoRef)
	require.Error(t, err, "locking without --reason must fail (required flag)")

	// lock with a reason
	out, err = fixture.Run(ctx, "issue", "lock", fmt.Sprintf("%d", num), "--reason", "off-topic", "--repo", repoRef)
	require.NoError(t, err, "issue lock --reason should not return an error")
	assert.Contains(t, out, "Locked issue #")
	assert.True(t, issueLocked(), "issue must be locked server-side after `issue lock`")

	// re-locking a locked issue is rejected with 409 by the server
	_, err = fixture.Run(ctx, "issue", "lock", fmt.Sprintf("%d", num), "--reason", "again", "--repo", repoRef)
	require.Error(t, err, "re-locking a locked issue must fail with 409")
	assert.Contains(t, err.Error(), "already locked")

	// unlock
	out, err = fixture.Run(ctx, "issue", "unlock", fmt.Sprintf("%d", num), "--repo", repoRef)
	require.NoError(t, err, "issue unlock should not return an error")
	assert.Contains(t, out, "Unlocked issue #")
	assert.False(t, issueLocked(), "issue must be unlocked server-side after `issue unlock`")
}

// serverHasLockAPI checks the instance version: the lock route exists from
// Forgejo 17 on. GET /api/v1/version is unauthenticated.
func serverHasLockAPI(t *testing.T, forgejoURL string) bool {
	t.Helper()
	resp, err := http.Get(forgejoURL + "/api/v1/version")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var v struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		return false
	}
	major, rest, _ := strings.Cut(v.Version, ".")
	minor, _, _ := strings.Cut(rest, ".")
	m, _ := strconv.Atoi(major)
	mi, _ := strconv.Atoi(minor)
	return m > 17 || (m == 17 && mi >= 0)
}
