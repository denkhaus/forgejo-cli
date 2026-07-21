//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/base64"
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

const runsWorkflowYAML = `name: Runs Test
on: [workflow_dispatch]
jobs:
  greet:
    runs-on: ubuntu-latest
    steps:
      - run: echo "runs list/view integration test"
`

// TestActionsRunsListAndView verifies `actions runs list` and `view` end-to-end
// against the live Forgejo. `view <N>` takes the run-number (the `#` shown by
// `runs list`, = ActionRun.Index), not the internal database id — so the test
// views by run-number and asserts an unknown run-number is rejected (#77).
func TestActionsRunsListAndView(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	f, err := NewTestFixture(t)
	require.NoError(t, err)
	repoName := GenerateRepoName("actions-runs")
	_, err = f.CreateRepoWithCleanup(ctx, repoName)
	require.NoError(t, err)

	owner := f.Owner()
	repoRef := owner + "/" + repoName

	require.NoError(t, commitRunsWorkflow(ctx, owner, repoName, ".forgejo/workflows/test.yml", runsWorkflowYAML))
	if err := dispatchRunsWorkflow(ctx, owner, repoName, "test.yml"); err != nil {
		t.Skipf("actions dispatch unavailable on this instance: %v", err)
	}
	runID, runIndex, htmlURL, err := waitForRunsRun(ctx, owner, repoName)
	require.NoError(t, err)
	t.Logf("run id=%d index=%d html_url=%s", runID, runIndex, htmlURL)

	// list (table) renders
	out, err := f.Run(ctx, "actions", "runs", "list", "--repo", repoRef, "-o", "table")
	require.NoError(t, err)
	assert.Contains(t, out, "WORKFLOW")

	// list (json) includes the run
	out, err = f.Run(ctx, "actions", "runs", "list", "--repo", repoRef)
	require.NoError(t, err)
	assert.Contains(t, out, fmt.Sprintf(`"num"`))

	// view by run-number (the # from `runs list`) must work
	out, err = f.Run(ctx, "actions", "runs", "view", fmt.Sprintf("%d", runIndex), "--repo", repoRef)
	require.NoError(t, err)
	assert.Contains(t, out, "status")

	// an unknown run-number is rejected — view keys on run-number, not internal id
	_, err = f.Run(ctx, "actions", "runs", "view", fmt.Sprintf("%d", runIndex+1000), "--repo", repoRef)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no workflow run with run-number")
}

// --- raw-HTTP helpers (mirror tests/integration/fixture.go) ---

func runsCreds() (baseURL, token string, err error) {
	baseURL = os.Getenv("FORGEJO_URL")
	token = os.Getenv("FORGEJO_TOKEN")
	if baseURL == "" || token == "" {
		return "", "", fmt.Errorf("FORGEJO_URL and FORGEJO_TOKEN must be set")
	}
	return baseURL, token, nil
}

func commitRunsWorkflow(ctx context.Context, owner, repo, path, content string) error {
	url, token, err := runsCreds()
	if err != nil {
		return err
	}
	apiURL := fmt.Sprintf("%s/api/v1/repos/%s/%s/contents/%s", url, owner, repo, path)
	body, _ := json.Marshal(map[string]string{
		"message": "add workflow",
		"content": base64.StdEncoding.EncodeToString([]byte(content)),
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "token "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("commit workflow: status %d, body: %s", resp.StatusCode, string(b))
	}
	return nil
}

func dispatchRunsWorkflow(ctx context.Context, owner, repo, file string) error {
	url, token, err := runsCreds()
	if err != nil {
		return err
	}
	branch, err := runsDefaultBranch(ctx, owner, repo)
	if err != nil {
		return err
	}
	apiURL := fmt.Sprintf("%s/api/v1/repos/%s/%s/actions/workflows/%s/dispatches", url, owner, repo, file)
	body, _ := json.Marshal(map[string]string{"ref": branch})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "token "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("dispatch workflow: status %d, body: %s", resp.StatusCode, string(b))
	}
	return nil
}

func runsDefaultBranch(ctx context.Context, owner, repo string) (string, error) {
	url, token, err := runsCreds()
	if err != nil {
		return "", err
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/api/v1/repos/%s/%s", url, owner, repo), nil)
	req.Header.Set("Authorization", "token "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get repo: status %d", resp.StatusCode)
	}
	var r struct {
		DefaultBranch string `json:"default_branch"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", err
	}
	if r.DefaultBranch == "" {
		r.DefaultBranch = "main"
	}
	return r.DefaultBranch, nil
}

func waitForRunsRun(ctx context.Context, owner, repo string) (id, index int64, htmlURL string, err error) {
	url, token, err := runsCreds()
	if err != nil {
		return 0, 0, "", err
	}
	apiURL := fmt.Sprintf("%s/api/v1/repos/%s/%s/actions/runs", url, owner, repo)
	deadline := time.Now().Add(30 * time.Second)
	for {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
		req.Header.Set("Authorization", "token "+token)
		resp, doErr := http.DefaultClient.Do(req)
		if doErr == nil && resp.StatusCode == http.StatusOK {
			var body struct {
				WorkflowRuns []struct {
					ID      int64  `json:"id"`
					Index   int64  `json:"index_in_repo"`
					HTMLURL string `json:"html_url"`
				} `json:"workflow_runs"`
			}
			if json.NewDecoder(resp.Body).Decode(&body) == nil && len(body.WorkflowRuns) > 0 {
				resp.Body.Close()
				r := body.WorkflowRuns[0]
				return r.ID, r.Index, r.HTMLURL, nil
			}
		}
		if resp != nil {
			resp.Body.Close()
		}
		if time.Now().After(deadline) {
			return 0, 0, "", fmt.Errorf("no action run listed within timeout")
		}
		select {
		case <-ctx.Done():
			return 0, 0, "", ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
