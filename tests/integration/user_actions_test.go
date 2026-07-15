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

// TestUserActions exercises user-scoped actions (decision #45, Option A) for the
// authenticated user: variables, runners (registration-token + list), and jobs.
//
// NOTE: user-scoped action SECRETS are intentionally not exercised — Forgejo
// 15.0.3 does not expose /user/actions/secrets (404), while it does expose
// variables/runners/jobs at user scope. The `user actions secret-*` commands
// remain for Forgejo versions that support them; see the follow-up issue.
func TestUserActions(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	f, err := NewTestFixture(t)
	require.NoError(t, err)

	// variables round-trip.
	_, err = f.Run(ctx, "user", "actions", "variable-list")
	require.NoError(t, err, "variable-list")
	_, err = f.Run(ctx, "user", "actions", "variable-set", "MY_USER_VAR", "--data", "val")
	require.NoError(t, err, "variable-set")
	out, err := f.Run(ctx, "user", "actions", "variable-get", "MY_USER_VAR")
	require.NoError(t, err)
	assert.Contains(t, out, "MY_USER_VAR")
	assert.Contains(t, out, "val")
	_, err = f.Run(ctx, "user", "actions", "variable-delete", "MY_USER_VAR")
	require.NoError(t, err, "variable-delete")

	// runners: registration-token (GetMyRunnerRegistrationToken) + list (no runners -> "[]").
	out, err = f.Run(ctx, "user", "actions", "runners", "registration-token")
	require.NoError(t, err)
	assert.Contains(t, out, "token")
	out, err = f.Run(ctx, "user", "actions", "runners", "list")
	require.NoError(t, err)
	assert.Equal(t, "[]", strings.TrimSpace(out))

	// jobs search (no jobs -> "[]").
	out, err = f.Run(ctx, "user", "actions", "jobs", "search")
	require.NoError(t, err)
	assert.Equal(t, "[]", strings.TrimSpace(out))
}
