//go:build integration

// Package integration provides integration tests for forgejo-cli.
package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestActionsJobViewAndRerun verifies `actions job view` / `actions job rerun`
// and `actions runs rerun` end-to-end against the live (ephemeral) Forgejo.
// No runner is registered on the test instance, so the dispatched run's job
// never completes — which makes the server's not-completed rejection (400) the
// deterministic rerun assertion, exactly the readable-error requirement of the
// SDK-17.0.2 adoption.
func TestActionsJobViewAndRerun(t *testing.T) {
	forgejoURL := os.Getenv("FORGEJO_URL")
	if forgejoURL == "" {
		t.Skip("FORGEJO_URL required for integration tests")
	}
	if !serverHasLockAPI(t, forgejoURL) {
		t.Skipf("actions job/rerun routes unavailable on this instance (needs Forgejo 17+)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	f, err := NewTestFixture(t)
	require.NoError(t, err)
	repoName := GenerateRepoName("actions-job")
	_, err = f.CreateRepoWithCleanup(ctx, repoName)
	require.NoError(t, err)

	owner := f.Owner()
	repoRef := owner + "/" + repoName

	require.NoError(t, commitRunsWorkflow(ctx, owner, repoName, ".forgejo/workflows/test.yml", runsWorkflowYAML))
	if err := dispatchRunsWorkflow(ctx, owner, repoName, "test.yml"); err != nil {
		t.Skipf("actions dispatch unavailable on this instance: %v", err)
	}
	runID, runIndex, _, err := waitForRunsRun(ctx, owner, repoName)
	require.NoError(t, err)
	t.Logf("run id=%d index=%d", runID, runIndex)

	// the run's jobs (created when the run is inserted — the runner never
	// claims them here); the job id is the internal id `job view` consumes
	jobID := waitForRunsJob(ctx, owner, repoName, runID)
	if jobID == 0 {
		t.Skip("run has no jobs on this instance — job view/rerun not testable")
	}

	// view: table output renders the job header + steps table
	out, err := f.Run(ctx, "actions", "job", "view", fmt.Sprintf("%d", jobID), "--repo", repoRef, "-o", "table")
	require.NoError(t, err)
	assert.Contains(t, out, "STATUS")
	assert.Contains(t, out, "STEP")

	// view: json output carries the job incl. its steps list
	out, err = f.Run(ctx, "actions", "job", "view", fmt.Sprintf("%d", jobID), "--repo", repoRef)
	require.NoError(t, err)
	assert.Contains(t, out, `"steps"`)
	assert.Contains(t, out, fmt.Sprintf(`"id":%d`, jobID))

	// rerun the not-completed run: the server rejects with 400, and the CLI
	// surfaces it as a readable error
	_, err = f.Run(ctx, "actions", "runs", "rerun", fmt.Sprintf("%d", runIndex), "--repo", repoRef)
	require.Error(t, err, "rerunning a not-completed run must fail")
	assert.Contains(t, err.Error(), "may not be completed")

	// rerun the not-completed job: same deterministic rejection
	_, err = f.Run(ctx, "actions", "job", "rerun", fmt.Sprintf("%d", jobID), "--repo", repoRef)
	require.Error(t, err, "rerunning a not-completed job must fail")
	assert.Contains(t, err.Error(), "may not be completed")
}

// waitForRunsJob polls the run's jobs and returns the first job's internal id,
// or 0 when no job appears within the timeout.
func waitForRunsJob(ctx context.Context, owner, repo string, runID int64) int64 {
	url, token, err := runsCreds()
	if err != nil {
		return 0
	}
	apiURL := fmt.Sprintf("%s/api/v1/repos/%s/%s/actions/runs/%d/jobs", url, owner, repo, runID)
	deadline := time.Now().Add(30 * time.Second)
	for {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
		req.Header.Set("Authorization", "token "+token)
		resp, doErr := http.DefaultClient.Do(req)
		if doErr == nil && resp.StatusCode == http.StatusOK {
			var body struct {
				Jobs []struct {
					ID int64 `json:"id"`
				} `json:"jobs"`
			}
			if json.NewDecoder(resp.Body).Decode(&body) == nil && len(body.Jobs) > 0 {
				resp.Body.Close()
				return body.Jobs[0].ID
			}
			if resp.Body != nil {
				io.Copy(io.Discard, resp.Body)
			}
		}
		if resp != nil {
			resp.Body.Close()
		}
		if time.Now().After(deadline) {
			return 0
		}
		select {
		case <-ctx.Done():
			return 0
		case <-time.After(time.Second):
		}
	}
}
