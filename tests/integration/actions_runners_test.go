//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestActionsRunnersListAndRegistrationToken verifies `actions runners list` and
// `registration-token` end-to-end against the live Forgejo. Runner view/delete
// require a registered act-runner and are not exercised here.
func TestActionsRunnersListAndRegistrationToken(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	f, err := NewTestFixture(t)
	require.NoError(t, err)
	repoName := GenerateRepoName("actions-runners")
	_, err = f.CreateRepoWithCleanup(ctx, repoName)
	require.NoError(t, err)

	repoRef := f.Owner() + "/" + repoName

	// list (default JSON) succeeds; with no runners registered the body is "[]".
	out, err := f.Run(ctx, "actions", "runners", "list", "--repo", repoRef)
	require.NoError(t, err)
	assert.Equal(t, "[]", strings.TrimSpace(out))

	// registration-token returns a token (JSON: {"token":"..."}).
	out, err = f.Run(ctx, "actions", "runners", "registration-token", "--repo", repoRef)
	require.NoError(t, err)
	assert.Contains(t, out, "token")
}
