//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestReleaseUpdatePreservesUnsetFields guards forgejo-cli #138/#140 end-to-end
// (review #519 follow-up, #141): a `release update` that omits a PATCH field
// must NOT blank it. Exercises the IsSet gates for TagName/Title/Target (each
// changed when its flag is set — target to a distinct ref, the head commit SHA,
// not a no-op default — and preserved when absent), the *string+omitempty
// semantics for Note (set, --body alias, --note-file, and the v16 no-op on
// body=""), and IsSet(NoteFile).
func TestReleaseUpdatePreservesUnsetFields(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	f, err := NewTestFixture(t)
	require.NoError(t, err)
	repoName := GenerateRepoName("release-update")
	_, err = f.CreateRepoWithCleanup(ctx, repoName)
	require.NoError(t, err)

	owner := f.Owner()
	repoRef := owner + "/" + repoName
	branch := defaultBranch(t, ctx, owner, repoName)
	headSHA := headCommit(t, ctx, owner, repoName, branch)

	// Seed: a release with a title and notes (target == default branch).
	_, err = f.Run(ctx, "release", "create", "--tag", "v1.0.0",
		"--title", "Original Title", "--note", "Original notes", "--repo", repoRef)
	require.NoError(t, err)

	id := releaseIDByTag(t, ctx, owner, repoName, "v1.0.0")

	// --note (no --title/--tag/--target): only note changes.
	_, err = f.Run(ctx, "release", "update", fmt.Sprintf("%d", id),
		"--note", "Updated notes", "--repo", repoRef)
	require.NoError(t, err)
	r := getRelease(t, ctx, owner, repoName, id)
	assert.Equal(t, "Updated notes", r.Body, "note must be updated")
	assert.Equal(t, "Original Title", r.Name, "title preserved when --title omitted (#138 class)")
	assert.Equal(t, "v1.0.0", r.TagName, "tag preserved when --tag omitted")
	assert.Equal(t, branch, r.Target, "target preserved when --target omitted")

	// --body (alias of --note): note changes via the alias path.
	_, err = f.Run(ctx, "release", "update", fmt.Sprintf("%d", id),
		"--body", "Via alias", "--repo", repoRef)
	require.NoError(t, err)
	r = getRelease(t, ctx, owner, repoName, id)
	assert.Equal(t, "Via alias", r.Body, "--body alias must set the note")
	assert.Equal(t, "Original Title", r.Name, "title preserved across --body alias")
	assert.Equal(t, branch, r.Target, "target preserved across --body alias")

	// --tag (no --title/--note/--target): tag changes, rest preserved.
	_, err = f.Run(ctx, "release", "update", fmt.Sprintf("%d", id),
		"--tag", "v2.0.0", "--repo", repoRef)
	require.NoError(t, err)
	r = getRelease(t, ctx, owner, repoName, id)
	assert.Equal(t, "v2.0.0", r.TagName, "tag must be updated")
	assert.Equal(t, "Via alias", r.Body, "notes preserved when --note omitted (#138)")
	assert.Equal(t, "Original Title", r.Name, "title preserved when --tag changes")
	assert.Equal(t, branch, r.Target, "target preserved when --tag changes")

	// --title (no --note/--tag/--target): title changes, notes preserved (#138).
	_, err = f.Run(ctx, "release", "update", fmt.Sprintf("%d", id),
		"--title", "New Title", "--repo", repoRef)
	require.NoError(t, err)
	r = getRelease(t, ctx, owner, repoName, id)
	assert.Equal(t, "New Title", r.Name, "title must be updated")
	assert.Equal(t, "Via alias", r.Body, "notes preserved when --title changes (#138)")
	assert.Equal(t, "v2.0.0", r.TagName, "tag preserved when --title changes")
	assert.Equal(t, branch, r.Target, "target preserved when --title changes")

	// --note-file (IsSet(NoteFile) + file-read path, ADR 0012): note from file.
	noteFile := filepath.Join(t.TempDir(), "notes.txt")
	require.NoError(t, os.WriteFile(noteFile, []byte("Notes from file"), 0o644))
	_, err = f.Run(ctx, "release", "update", fmt.Sprintf("%d", id),
		"--note-file", noteFile, "--repo", repoRef)
	require.NoError(t, err)
	r = getRelease(t, ctx, owner, repoName, id)
	assert.Equal(t, "Notes from file", r.Body, "--note-file must set the note from file content")
	assert.Equal(t, "New Title", r.Name, "title preserved across --note-file")
	assert.Equal(t, "v2.0.0", r.TagName, "tag preserved across --note-file")
	assert.Equal(t, branch, r.Target, "target preserved across --note-file")

	// --note "" (empty value): Forgejo v16.0.2 treats body="" as a no-op (it does
	// NOT clear), so the notes are preserved. OptionalString("") still serializes
	// body="" on the wire (guarded by the SDK Marshall test and the TestNoteOption
	// unit); the server just ignores an empty body. Asserting the no-op keeps the
	// test honest about what v16 actually does.
	_, err = f.Run(ctx, "release", "update", fmt.Sprintf("%d", id),
		"--note", "", "--repo", repoRef)
	require.NoError(t, err)
	r = getRelease(t, ctx, owner, repoName, id)
	assert.Equal(t, "Notes from file", r.Body, "Forgejo v16 treats body='' as a no-op: notes preserved, not cleared")
	assert.Equal(t, "New Title", r.Name, "title preserved across --note ''")
	assert.Equal(t, "v2.0.0", r.TagName, "tag preserved across --note ''")
	assert.Equal(t, branch, r.Target, "target preserved across --note ''")

	// --target <head SHA> (no --note/--tag/--title): target changes to a DISTINCT
	// ref (commit SHA, not the pre-existing default branch) — proves the gate
	// fires and sends target_commitish, not just that it equals the default.
	_, err = f.Run(ctx, "release", "update", fmt.Sprintf("%d", id),
		"--target", headSHA, "--repo", repoRef)
	require.NoError(t, err)
	r = getRelease(t, ctx, owner, repoName, id)
	assert.Equal(t, headSHA, r.Target, "target must change to the distinct ref (--target gate fires)")
	assert.NotEqual(t, branch, r.Target, "target must differ from the default branch (distinct-ref assert)")
	assert.Equal(t, "New Title", r.Name, "title preserved across --target")
	assert.Equal(t, "Notes from file", r.Body, "notes preserved across --target")
	assert.Equal(t, "v2.0.0", r.TagName, "tag preserved across --target")
}

// --- raw-HTTP helpers (mirror tests/integration/actions_runs_test.go) ---

// releaseFields is the GET-response shape for the fields under test.
// GET response: name=title, body=notes, tag_name=tag, target_commitish=target
// (these map to EditReleaseOption.Title/Note/TagName/Target on the write side).
type releaseFields struct {
	Name    string `json:"name"`             // title
	Body    string `json:"body"`             // notes
	TagName string `json:"tag_name"`         // tag
	Target  string `json:"target_commitish"` // branch/commit
}

func releaseCreds() (baseURL, token string, err error) {
	baseURL = os.Getenv("FORGEJO_URL")
	token = os.Getenv("FORGEJO_TOKEN")
	if baseURL == "" || token == "" {
		return "", "", fmt.Errorf("FORGEJO_URL and FORGEJO_TOKEN must be set")
	}
	return baseURL, token, nil
}

func defaultBranch(t *testing.T, ctx context.Context, owner, repo string) string {
	t.Helper()
	url, token, err := releaseCreds()
	require.NoError(t, err)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/api/v1/repos/%s/%s", url, owner, repo), nil)
	req.Header.Set("Authorization", "token "+token)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode, "get repo")
	var r struct {
		DefaultBranch string `json:"default_branch"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&r))
	if r.DefaultBranch == "" {
		r.DefaultBranch = "main"
	}
	return r.DefaultBranch
}

func headCommit(t *testing.T, ctx context.Context, owner, repo, branch string) string {
	t.Helper()
	url, token, err := releaseCreds()
	require.NoError(t, err)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/api/v1/repos/%s/%s/branches/%s", url, owner, repo, branch), nil)
	req.Header.Set("Authorization", "token "+token)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode, "get branch")
	var r struct {
		Commit struct {
			ID string `json:"id"`
		} `json:"commit"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&r))
	require.NotEmpty(t, r.Commit.ID, "head commit sha")
	return r.Commit.ID
}

func releaseIDByTag(t *testing.T, ctx context.Context, owner, repo, tag string) int64 {
	t.Helper()
	url, token, err := releaseCreds()
	require.NoError(t, err)
	apiURL := fmt.Sprintf("%s/api/v1/repos/%s/%s/releases/tags/%s", url, owner, repo, tag)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	req.Header.Set("Authorization", "token "+token)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equalf(t, http.StatusOK, resp.StatusCode, "get release by tag %s", tag)
	var r struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&r))
	require.NotZero(t, r.ID, "release id")
	return r.ID
}

func getRelease(t *testing.T, ctx context.Context, owner, repo string, id int64) releaseFields {
	t.Helper()
	url, token, err := releaseCreds()
	require.NoError(t, err)
	apiURL := fmt.Sprintf("%s/api/v1/repos/%s/%s/releases/%d", url, owner, repo, id)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	req.Header.Set("Authorization", "token "+token)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equalf(t, http.StatusOK, resp.StatusCode, "get release %d", id)
	var r releaseFields
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&r))
	return r
}
