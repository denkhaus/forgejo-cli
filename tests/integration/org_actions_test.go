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

// TestOrgActions exercises org-scoped actions (decision #45, Option A):
// secrets, variables, and runner registration-token/list against a live Forgejo.
func TestOrgActions(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	f, err := NewTestFixture(t)
	require.NoError(t, err)
	orgName := GenerateRepoName("org-actions")

	_, err = f.Run(ctx, "org", "create", "--name", orgName)
	require.NoError(t, err, "create org")
	t.Cleanup(func() {
		_, _ = f.Run(context.Background(), "org", "delete", orgName)
	})

	// secrets: list (empty ok); set; list now contains the name; delete.
	_, err = f.Run(ctx, "org", "actions", "secret-list", orgName)
	require.NoError(t, err, "secret-list empty")

	_, err = f.Run(ctx, "org", "actions", "secret-set", orgName, "MY_SECRET", "--data", "shhh")
	require.NoError(t, err, "secret-set")
	out, err := f.Run(ctx, "org", "actions", "secret-list", orgName)
	require.NoError(t, err)
	assert.Contains(t, out, "MY_SECRET")
	_, err = f.Run(ctx, "org", "actions", "secret-delete", orgName, "MY_SECRET")
	require.NoError(t, err, "secret-delete")

	// variables: set; get returns name + value; delete.
	_, err = f.Run(ctx, "org", "actions", "variable-set", orgName, "MY_VAR", "--data", "val")
	require.NoError(t, err, "variable-set")
	out, err = f.Run(ctx, "org", "actions", "variable-get", orgName, "MY_VAR")
	require.NoError(t, err)
	assert.Contains(t, out, "MY_VAR")
	assert.Contains(t, out, "val")
	_, err = f.Run(ctx, "org", "actions", "variable-delete", orgName, "MY_VAR")
	require.NoError(t, err, "variable-delete")

	// runners: registration-token returns a token; list (no runners) -> "[]".
	out, err = f.Run(ctx, "org", "actions", "runners", "registration-token", orgName)
	require.NoError(t, err)
	assert.Contains(t, out, "token")
	out, err = f.Run(ctx, "org", "actions", "runners", "list", orgName)
	require.NoError(t, err)
	assert.Equal(t, "[]", strings.TrimSpace(out))
}
