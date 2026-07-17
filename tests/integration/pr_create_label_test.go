//go:build integration

// Package integration provides integration tests for forgejo-cli.
package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestPRCreateAppliesLabelByName guards #70: `pr create --label <name>` must
// actually apply the label to the created PR, end-to-end against a real Forgejo.
//
// The previous implementation passed label names and swallowed the
// AddIssueLabels error, so labels were silently dropped. Like the issue-side
// test (#65), the create path is verified via the server API (ground truth),
// not CLI output, and is compared against the known-good `pr label --add` path
// on the same repo/labels.
func TestPRCreateAppliesLabelByName(t *testing.T) {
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

	repoName := GenerateRepoName("pr-create-label")
	_, err = fixture.CreateRepoWithCleanup(ctx, repoName)
	require.NoError(t, err, "Failed to create test repository")

	owner := fixture.Owner()
	repo := fixture.RepoName()
	const labelName = "bug" // one of defaultTestLabels created by the fixture

	// Path A: create a PR with --label by name (the path reported broken in #70).
	// Each PR needs its own head branch (one open PR per head:base pair).
	headA := "pr-create-label-a"
	_, err = fixture.Run(ctx, "branch", "create", headA)
	require.NoError(t, err, "Failed to create head branch A")
	out, err := fixture.Run(ctx, "pr", "create", "--title", "create-with-label", "--body", "repro #70", "--head", headA, "--base", "main", "--label", labelName)
	require.NoError(t, err, "pr create --label should not return an error")
	prA := AssertPRCreated(t, out, "create-with-label")
	labelsAfterCreate := getPRLabelNames(t, ctx, owner, repo, prA.Num)
	t.Logf("pr create --label %q => server labels: %v", labelName, labelsAfterCreate)

	// Path B: the reportedly-working add-by-name path, for comparison on the same repo.
	headB := "pr-create-label-b"
	_, err = fixture.Run(ctx, "branch", "create", headB)
	require.NoError(t, err, "Failed to create head branch B")
	out2, err := fixture.Run(ctx, "pr", "create", "--title", "add-with-label", "--body", "repro #70 baseline", "--head", headB, "--base", "main")
	require.NoError(t, err, "pr create (baseline) should not return an error")
	prB := AssertPRCreated(t, out2, "add-with-label")
	_, err = fixture.Run(ctx, "pr", "label", fmt.Sprintf("%d", prB.Num), "--add", labelName)
	require.NoError(t, err, "pr label --add should not return an error")
	labelsAfterAdd := getPRLabelNames(t, ctx, owner, repo, prB.Num)
	t.Logf("pr label --add %q => server labels: %v", labelName, labelsAfterAdd)

	// Path B is the known-good baseline: if names work at all, this must pass.
	require.Contains(t, labelsAfterAdd, labelName,
		"baseline failure: pr label --add %q did not apply the label (names may be rejected by this server)", labelName)

	// The actual regression assertion.
	require.Contains(t, labelsAfterCreate, labelName,
		"pr create --label %q did not apply the label (#70)", labelName)
}

// getPRLabelNames reads a PR's label names directly from the Forgejo API,
// bypassing CLI parsing, so the assertion reflects server ground truth.
// PRs are fetched via /pulls/{index}; their label shape matches issues.
func getPRLabelNames(t *testing.T, ctx context.Context, owner, repo string, prNum int64) []string {
	t.Helper()
	url := fmt.Sprintf("%s/api/v1/repos/%s/%s/pulls/%d", os.Getenv("FORGEJO_URL"), owner, repo, prNum)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "token "+os.Getenv("FORGEJO_TOKEN"))

	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode, "GET pull %d returned non-200", prNum)

	var body struct {
		Labels []struct {
			Name string `json:"name"`
		} `json:"labels"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))

	names := make([]string, 0, len(body.Labels))
	for _, l := range body.Labels {
		names = append(names, l.Name)
	}
	return names
}
