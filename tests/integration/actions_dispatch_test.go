//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// dispatchWorkflowYAML opts into workflow_dispatch and declares an `env` input,
// so `actions dispatch --input env=...` is a valid trigger.
const dispatchWorkflowYAML = `name: Dispatch Test
on:
  workflow_dispatch:
    inputs:
      env:
        description: target environment
        required: false
        default: staging
jobs:
  greet:
    runs-on: ubuntu-latest
    steps:
      - run: echo "dispatched ${{ inputs.env }}"
`

// TestActionsDispatch verifies `actions dispatch <file> [--ref] [--input k=v]`
// end-to-end against the live (ephemeral) Forgejo: it commits a workflow_dispatch
// workflow, triggers it via the CLI under test, and confirms a run is created.
//
// No runner is registered on the test instance, so the run will not execute —
// but workflow_dispatch must still create a run (cf. TestActionsRunsListAndView,
// which relies on the same behaviour).
func TestActionsDispatch(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	f, err := NewTestFixture(t)
	require.NoError(t, err)
	repoName := GenerateRepoName("actions-dispatch")
	_, err = f.CreateRepoWithCleanup(ctx, repoName)
	require.NoError(t, err)

	owner := f.Owner()
	repoRef := owner + "/" + repoName

	require.NoError(t, commitRunsWorkflow(ctx, owner, repoName, ".forgejo/workflows/test.yml", dispatchWorkflowYAML))

	branch, err := runsDefaultBranch(ctx, owner, repoName)
	require.NoError(t, err)

	// Trigger via the real CLI command under test (exercises --ref and --input).
	// Forgejo returns 204 No Content (no created-run body), so the command prints
	// a success message rather than a run view.
	out, err := f.Run(ctx, "actions", "dispatch", "test.yml", "--repo", repoRef, "--ref", branch, "--input", "env=prod")
	require.NoError(t, err, "actions dispatch failed, output: %s", out)
	assert.Contains(t, out, "Dispatched")

	// A run must have been created — prove it via the runs API + `runs list`.
	id, index, htmlURL, err := waitForRunsRun(ctx, owner, repoName)
	require.NoError(t, err)
	t.Logf("dispatched run id=%d index=%d html_url=%s", id, index, htmlURL)

	listOut, err := f.Run(ctx, "actions", "runs", "list", "--repo", repoRef)
	require.NoError(t, err)
	assert.Contains(t, listOut, `"num"`)
}
