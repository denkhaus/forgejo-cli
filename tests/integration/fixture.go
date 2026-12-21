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

	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/require"
)

// Default test labels to create in test repos
var defaultTestLabels = []struct {
	Name        string
	Color       string
	Description string
}{
	{"bug", "d73a4a", "Something isn't working"},
	{"enhancement", "a2eeef", "New feature or request"},
	{"documentation", "0075ca", "Improvements or additions to documentation"},
	{"priority", "fbca04", "High priority work"},
	{"ready", "0e8a16", "Ready for work"},
	{"review", "5319e7", "Needs review"},
	{"feature", "1d76db", "New feature"},
}

// TestFixture provides test fixture management and repo creation/cleanup.
type TestFixture struct {
	cli      *CLI
	repoName string
	owner    string
	env      map[string]string
	t        *testing.T
}

// NewTestFixture creates a new test fixture.
// It builds the CLI binary if needed, registers cleanup with t.Cleanup
func NewTestFixture(t *testing.T) (*TestFixture, error) {
	cli, err := NewCLI()
	if err != nil {
		return nil, fmt.Errorf("creating CLI: %w", err)
	}

	fixture := &TestFixture{
		cli:   cli,
		env:   make(map[string]string),
		owner: os.Getenv("FORGEJO_OWNER"),
		t:     t,
	}

	// Set default env vars from environment
	for _, envVar := range []string{"FORGEJO_URL", "FORGEJO_TOKEN", "FORGEJO_REPO"} {
		if val := os.Getenv(envVar); val != "" {
			fixture.env[envVar] = val
		}
	}

	return fixture, nil
}

// CreateRepo creates a test repository with the given name.
func (f *TestFixture) CreateRepo(ctx context.Context, name string) (*RepoResponse, error) {
	// Run repo create command (output is JSON by default)
	output, err := f.cli.RunWithEnv(ctx, f.env, "repo", "create", "--name", name)
	if err != nil {
		return nil, fmt.Errorf("creating repo: %w", err)
	}

	var repo RepoResponse
	if err := json.Unmarshal([]byte(output), &repo); err != nil {
		return nil, fmt.Errorf("parsing repo response: %w", err)
	}

	f.repoName = name
	return &repo, nil
}

// DeleteRepo deletes a repository by name using direct API call.
// Note: The CLI doesn't have a repo delete command, so we use the API directly.
func (f *TestFixture) DeleteRepo(ctx context.Context, name string) error {
	forgejoURL := os.Getenv("FORGEJO_URL")
	forgejoToken := os.Getenv("FORGEJO_TOKEN")
	owner := f.owner
	if owner == "" {
		owner = os.Getenv("FORGEJO_OWNER")
	}

	if forgejoURL == "" || forgejoToken == "" || owner == "" {
		return fmt.Errorf("FORGEJO_URL, FORGEJO_TOKEN, and FORGEJO_OWNER required for repo deletion")
	}

	// Build the API URL
	apiURL := fmt.Sprintf("%s/api/v1/repos/%s/%s", forgejoURL, owner, name)

	// Create the request
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, apiURL, nil)
	if err != nil {
		return fmt.Errorf("creating delete request: %w", err)
	}
	req.Header.Set("Authorization", "token "+forgejoToken)

	// Execute the request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("deleting repo: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("deleting repo: unexpected status %d", resp.StatusCode)
	}

	return nil
}

// CreateDefaultLabels creates the default test labels in the repository.
func (f *TestFixture) CreateDefaultLabels(ctx context.Context) error {
	forgejoURL := os.Getenv("FORGEJO_URL")
	forgejoToken := os.Getenv("FORGEJO_TOKEN")

	repoRef := f.env["FORGEJO_REPO"]
	if repoRef == "" {
		return fmt.Errorf("FORGEJO_REPO not set in fixture")
	}

	owner, repo, err := parseRepoRef(repoRef)
	if err != nil {
		return err
	}

	client := &http.Client{Timeout: 30 * time.Second}

	for _, label := range defaultTestLabels {
		apiURL := fmt.Sprintf("%s/api/v1/repos/%s/%s/labels", forgejoURL, owner, repo)

		body := map[string]string{
			"name":        label.Name,
			"color":       label.Color,
			"description": label.Description,
		}
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshaling label body: %w", err)
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(bodyBytes))
		if err != nil {
			return fmt.Errorf("creating label request: %w", err)
		}
		req.Header.Set("Authorization", "token "+forgejoToken)
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("creating label %s: %w", label.Name, err)
		}
		resp.Body.Close()

		// 201 Created is success, 409 Conflict means label already exists (also OK)
		if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusConflict {
			return fmt.Errorf("creating label %s: unexpected status %d", label.Name, resp.StatusCode)
		}
	}

	return nil
}

// InitializeRepo creates an initial file in the repo so branches can be created.
func (f *TestFixture) InitializeRepo(ctx context.Context) error {
	forgejoURL := os.Getenv("FORGEJO_URL")
	forgejoToken := os.Getenv("FORGEJO_TOKEN")

	repoRef := f.env["FORGEJO_REPO"]
	if repoRef == "" {
		return fmt.Errorf("FORGEJO_REPO not set in fixture")
	}

	owner, repo, err := parseRepoRef(repoRef)
	if err != nil {
		return err
	}

	// Create README.md file (base64 encoded content)
	apiURL := fmt.Sprintf("%s/api/v1/repos/%s/%s/contents/README.md", forgejoURL, owner, repo)

	// "# Test Repository\n\nAutomatically created for integration testing."
	content := "IyBUZXN0IFJlcG9zaXRvcnkKCkF1dG9tYXRpY2FsbHkgY3JlYXRlZCBmb3IgaW50ZWdyYXRpb24gdGVzdGluZy4="

	body := map[string]interface{}{
		"message": "Initial commit",
		"content": content,
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshaling file body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("creating file request: %w", err)
	}
	req.Header.Set("Authorization", "token "+forgejoToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("creating file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("creating file: unexpected status %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}

// CommitFileToBranch creates a file on the given branch via the contents
// API, producing a real commit. The merge_pr phase needs a PR with a
// non-empty diff: Forgejo refuses to merge empty PRs with 405 "Please
// try again later", and a branch created with `branch create` alone
// carries no changes.
func (f *TestFixture) CommitFileToBranch(ctx context.Context, path, content, branch string) error {
	forgejoURL := os.Getenv("FORGEJO_URL")
	forgejoToken := os.Getenv("FORGEJO_TOKEN")

	repoRef := f.env["FORGEJO_REPO"]
	if repoRef == "" {
		return fmt.Errorf("FORGEJO_REPO not set in fixture")
	}

	owner, repo, err := parseRepoRef(repoRef)
	if err != nil {
		return err
	}

	apiURL := fmt.Sprintf("%s/api/v1/repos/%s/%s/contents/%s", forgejoURL, owner, repo, path)

	body := map[string]interface{}{
		"message": "add " + path + " for PR merge test",
		"content": base64.StdEncoding.EncodeToString([]byte(content)),
		"branch":  branch,
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshaling file body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("creating file request: %w", err)
	}
	req.Header.Set("Authorization", "token "+forgejoToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("creating file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("creating file: unexpected status %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}

// CreateIssueDependency creates a dependency between two issues using direct API call.
// The issue with issueNum will depend on the issue with dependsOn number.
func (f *TestFixture) CreateIssueDependency(ctx context.Context, issueNum, dependsOn int64) error {
	forgejoURL := os.Getenv("FORGEJO_URL")
	forgejoToken := os.Getenv("FORGEJO_TOKEN")

	repoRef := f.env["FORGEJO_REPO"]
	if repoRef == "" {
		return fmt.Errorf("FORGEJO_REPO not set in fixture")
	}

	owner, repo, err := parseRepoRef(repoRef)
	if err != nil {
		return err
	}

	// Forgejo API: POST /repos/{owner}/{repo}/issues/{index}/dependencies
	// Body: {"newDependency": issue_index} (issue number, not ID)
	apiURL := fmt.Sprintf("%s/api/v1/repos/%s/%s/issues/%d/dependencies",
		forgejoURL, owner, repo, issueNum)

	// Use the issue index (number), not the internal ID
	body := map[string]int64{"newDependency": dependsOn}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshaling dependency body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("creating dependency request: %w", err)
	}
	req.Header.Set("Authorization", "token "+forgejoToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("creating dependency: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("creating dependency: unexpected status %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}

// getIssueID gets the internal issue ID from the issue number.
func (f *TestFixture) getIssueID(ctx context.Context, owner, repo string, issueNum int64) (int64, error) {
	forgejoURL := os.Getenv("FORGEJO_URL")
	forgejoToken := os.Getenv("FORGEJO_TOKEN")

	apiURL := fmt.Sprintf("%s/api/v1/repos/%s/%s/issues/%d", forgejoURL, owner, repo, issueNum)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return 0, fmt.Errorf("creating get issue request: %w", err)
	}
	req.Header.Set("Authorization", "token "+forgejoToken)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("getting issue: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("getting issue: unexpected status %d", resp.StatusCode)
	}

	var issue struct {
		ID int64 `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&issue); err != nil {
		return 0, fmt.Errorf("decoding issue response: %w", err)
	}

	return issue.ID, nil
}

// parseRepoRef parses owner/repo format.
func parseRepoRef(ref string) (owner, repo string, err error) {
	parts := splitRepoRef(ref)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repo format: %s (expected owner/repo)", ref)
	}
	return parts[0], parts[1], nil
}

// splitRepoRef splits a repo reference into owner and repo name.
func splitRepoRef(ref string) []string {
	for i := 0; i < len(ref); i++ {
		if ref[i] == '/' {
			return []string{ref[:i], ref[i+1:]}
		}
	}
	return nil
}

// CreateRepoWithCleanup creates a repository, initializes it with labels and a file,
// and registers automatic cleanup with t.Cleanup.
// It also sets FORGEJO_REPO env var for subsequent operations.
func (f *TestFixture) CreateRepoWithCleanup(ctx context.Context, name string) (*RepoResponse, error) {
	repo, err := f.CreateRepo(ctx, name)
	if err != nil {
		return nil, err
	}

	// Set FORGEJO_REPO env var for subsequent operations
	f.SetEnv("FORGEJO_REPO", f.owner+"/"+name)

	// Register cleanup to delete the repo when test completes
	f.t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := f.DeleteRepo(cleanupCtx, name); err != nil {
			// Log but don't fail - cleanup should be best effort
			f.t.Logf("Warning: failed to cleanup repo %s: %v", name, err)
		}
	})

	// Create default labels
	if err := f.CreateDefaultLabels(ctx); err != nil {
		f.t.Logf("Warning: failed to create labels: %v", err)
	}

	// Initialize repo with a file so branches can be created
	if err := f.InitializeRepo(ctx); err != nil {
		f.t.Logf("Warning: failed to initialize repo: %v", err)
	}

	return repo, nil
}

// CLI returns the CLI wrapper for direct command execution.
func (f *TestFixture) CLI() *CLI {
	return f.cli
}

// Owner returns the configured owner (username).
func (f *TestFixture) Owner() string {
	return f.owner
}

// RepoName returns the current test repository name.
func (f *TestFixture) RepoName() string {
	return f.repoName
}

// SetEnv sets an environment variable for CLI execution.
func (f *TestFixture) SetEnv(key, value string) {
	f.env[key] = value
}

// Run executes a CLI command with the fixture's environment.
func (f *TestFixture) Run(ctx context.Context, args ...string) (string, error) {
	return f.cli.RunWithEnv(ctx, f.env, args...)
}

// AssertSuccess asserts the output is a success response.
func (f *TestFixture) AssertSuccess(output string) shared.LabelOperationResponse {
	return AssertSuccess(f.t, output)
}

// AssertIssueCreated asserts an issue was created with expected title.
func (f *TestFixture) AssertIssueCreated(output string, expectedTitle string) shared.IssueListItem {
	return AssertIssueCreated(f.t, output, expectedTitle)
}

// RequireNoError fails the test if err is not nil.
func (f *TestFixture) RequireNoError(err error, msgAndArgs ...interface{}) {
	require.NoError(f.t, err, msgAndArgs...)
}

// timestamp generates a unix timestamp for unique repo naming.
func timestamp() string {
	return fmt.Sprintf("%d", time.Now().Unix())
}

// GenerateRepoName generates a unique repo name for testing.
func GenerateRepoName(prefix string) string {
	if prefix == "" {
		prefix = "forgejo-cli-test"
	}
	return prefix + "-" + timestamp()
}
