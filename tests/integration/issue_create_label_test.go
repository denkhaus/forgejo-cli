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

// TestIssueCreateAppliesLabelByName guards that `issue create --label <name>`
// actually applies the label, end-to-end against a real Forgejo. It fills a
// coverage gap: the integration suite previously exercised `issue label
// --add/--remove/--set` but never `issue create --label` (only a unit test did,
// and it asserts AddIssueLabels is *called* — not that a label lands).
//
// The create path is compared against the known-good `issue label --add` path on
// the same repo/labels, and both are verified via the server API (ground truth),
// not CLI output. Surfaced while investigating #65, which turned out to be a
// non-existent-label silent-skip rather than a code bug.
func TestIssueCreateAppliesLabelByName(t *testing.T) {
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

	repoName := GenerateRepoName("issue-create-label")
	_, err = fixture.CreateRepoWithCleanup(ctx, repoName)
	require.NoError(t, err, "Failed to create test repository")

	owner := fixture.Owner()
	repo := fixture.RepoName()
	const labelName = "bug" // one of defaultTestLabels created by the fixture

	// Path A: create with --label by name (the path reported broken in #65).
	out, err := fixture.Run(ctx, "issue", "create", "--title", "create-with-label", "--body", "repro #65", "--label", labelName)
	require.NoError(t, err, "issue create --label should not return an error")
	created := fixture.AssertIssueCreated(out, "create-with-label")
	labelsAfterCreate := getIssueLabelNames(t, ctx, owner, repo, created.Num)
	t.Logf("create --label %q => server labels: %v", labelName, labelsAfterCreate)

	// Path B: the reportedly-working add-by-name path, for comparison on the same repo.
	out2, err := fixture.Run(ctx, "issue", "create", "--title", "add-with-label", "--body", "repro #65 baseline")
	require.NoError(t, err, "issue create (baseline) should not return an error")
	baseline := fixture.AssertIssueCreated(out2, "add-with-label")
	_, err = fixture.Run(ctx, "issue", "label", fmt.Sprintf("%d", baseline.Num), "--add", labelName)
	require.NoError(t, err, "issue label --add should not return an error")
	labelsAfterAdd := getIssueLabelNames(t, ctx, owner, repo, baseline.Num)
	t.Logf("label --add %q => server labels: %v", labelName, labelsAfterAdd)

	// Path B is the known-good baseline: if names work at all, this must pass.
	require.Contains(t, labelsAfterAdd, labelName,
		"baseline failure: issue label --add %q did not apply the label (names may be rejected by this server)", labelName)

	// The actual regression assertion.
	require.Contains(t, labelsAfterCreate, labelName,
		"issue create --label %q did not apply the label (#65)", labelName)
}

// getIssueLabelNames reads an issue's label names directly from the Forgejo API,
// bypassing CLI parsing, so the assertion reflects server ground truth.
func getIssueLabelNames(t *testing.T, ctx context.Context, owner, repo string, issueNum int64) []string {
	t.Helper()
	url := fmt.Sprintf("%s/api/v1/repos/%s/%s/issues/%d", os.Getenv("FORGEJO_URL"), owner, repo, issueNum)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "token "+os.Getenv("FORGEJO_TOKEN"))

	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode, "GET issue %d returned non-200", issueNum)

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
