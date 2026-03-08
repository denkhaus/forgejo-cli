//go:build integration

package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTestFixture_New(t *testing.T) {
	fixture, err := NewTestFixture(t)
	require.NoError(t, err)
	require.NotNil(t, fixture)
}

func TestTestFixture_CreateRepo(t *testing.T) {
	// Skip if no credentials available
	if os.Getenv("FORGEJO_URL") == "" || os.Getenv("FORGEJO_TOKEN") == "" {
		t.Skip("FORGEJO_URL and FORGEJO_TOKEN required for integration tests")
	}

	fixture, err := NewTestFixture(t)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	repoName := "forgejo-cli-test-" + time.Now().Format("20060102-150405")
	repo, err := fixture.CreateRepo(ctx, repoName)
	require.NoError(t, err)
	require.NotNil(t, repo)
	require.Equal(t, repoName, repo.Name)
	require.NotZero(t, repo.ID)
}

func TestTestFixture_DeleteRepo(t *testing.T) {
	// Skip if no credentials available
	if os.Getenv("FORGEJO_URL") == "" || os.Getenv("FORGEJO_TOKEN") == "" {
		t.Skip("FORGEJO_URL and FORGEJO_TOKEN required for integration tests")
	}

	fixture, err := NewTestFixture(t)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create a repo to delete
	repoName := "forgejo-cli-test-delete-" + time.Now().Format("20060102-150405")
	repo, err := fixture.CreateRepo(ctx, repoName)
	require.NoError(t, err)

	// Delete the repo
	err = fixture.DeleteRepo(ctx, repo.Name)
	require.NoError(t, err)
}

func TestTestFixture_WithCleanup(t *testing.T) {
	// Skip if no credentials available
	if os.Getenv("FORGEJO_URL") == "" || os.Getenv("FORGEJO_TOKEN") == "" {
		t.Skip("FORGEJO_URL and FORGEJO_TOKEN required for integration tests")
	}

	fixture, err := NewTestFixture(t)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// CreateRepoWithCleanup should create repo and register cleanup
	repoName := "forgejo-cli-test-cleanup-" + time.Now().Format("20060102-150405")
	repo, err := fixture.CreateRepoWithCleanup(ctx, repoName)
	require.NoError(t, err)
	require.NotNil(t, repo)
	require.Equal(t, repoName, repo.Name)
	// Cleanup is registered with t.Cleanup() and will run when test completes
}
