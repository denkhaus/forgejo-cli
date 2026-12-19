//go:build integration

package integration

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/require"
)

// TestLoginCommand tests the auth login command flow.
// It verifies URL validation, token validation, and credential storage.
func TestLoginCommand(t *testing.T) {
	// Skip if no credentials available
	forgejoURL := os.Getenv("FORGEJO_URL")
	forgejoToken := os.Getenv("FORGEJO_TOKEN")
	if forgejoURL == "" || forgejoToken == "" {
		t.Skip("FORGEJO_URL and FORGEJO_TOKEN required for integration tests")
	}

	cli, err := NewCLI()
	require.NoError(t, err, "Failed to create CLI")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	t.Run("validates_url_required", func(t *testing.T) {
		// Try login without URL - should fail
		env := map[string]string{
			"FORGEJO_TOKEN": forgejoToken,
		}
		_, err := cli.RunWithEnv(ctx, env, "login", "--url", "", "--token", forgejoToken)
		require.Error(t, err, "Should fail when URL is empty")
	})

	t.Run("validates_token_required", func(t *testing.T) {
		// Try login without token - should fail
		env := map[string]string{
			"FORGEJO_URL": forgejoURL,
		}
		_, err := cli.RunWithEnv(ctx, env, "login", "--url", forgejoURL, "--token", "")
		require.Error(t, err, "Should fail when token is empty")
	})

	t.Run("login_with_valid_credentials", func(t *testing.T) {
		// Login with valid credentials should succeed
		env := map[string]string{
			"FORGEJO_URL":   forgejoURL,
			"FORGEJO_TOKEN": forgejoToken,
		}
		output, err := cli.RunWithEnv(ctx, env, "login", "--url", forgejoURL, "--token", forgejoToken)
		require.NoError(t, err, "Login should succeed with valid credentials")
		require.Contains(t, output, "success", "Output should indicate success")
	})

	// Hard fact for the urfave/cli v3 root-flag question: --config is honored in
	// either position and routes login to the override path (ADR 0008).
	t.Run("login honors --config before subcommand", func(t *testing.T) {
		cfg := filepath.Join(t.TempDir(), "before.yaml")
		env := map[string]string{"FORGEJO_URL": forgejoURL, "FORGEJO_TOKEN": forgejoToken}
		_, err := cli.RunWithEnv(ctx, env, "--config", cfg, "login", "--url", forgejoURL, "--token", forgejoToken)
		require.NoError(t, err)
		require.FileExists(t, cfg, "--config before subcommand must route login to the override")
	})
	t.Run("login honors --config after subcommand", func(t *testing.T) {
		cfg := filepath.Join(t.TempDir(), "after.yaml")
		env := map[string]string{"FORGEJO_URL": forgejoURL, "FORGEJO_TOKEN": forgejoToken}
		_, err := cli.RunWithEnv(ctx, env, "login", "--config", cfg, "--url", forgejoURL, "--token", forgejoToken)
		require.NoError(t, err)
		require.FileExists(t, cfg, "--config after subcommand must route login to the override")
	})

	t.Run("logout_cleanup", func(t *testing.T) {
		// Ensure we can logout to clean up any stored credentials
		env := map[string]string{
			"FORGEJO_URL": forgejoURL,
		}
		_, _ = cli.RunWithEnv(ctx, env, "logout", "--url", forgejoURL)
		// Logout should not error even if no credentials stored
	})
}

// TestFullLifecycle tests the complete CLI workflow against a real Forgejo instance.
// It creates a test repository, runs all commands, and cleans up.
func TestFullLifecycle(t *testing.T) {
	// Skip if no credentials available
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

	var repoName string
	var issue1Num, issue2Num int64

	// Phase 1: Repository Setup
	t.Run("Phase1_Repository", func(t *testing.T) {
		repoName = GenerateRepoName("forgejo-cli-test")
		repo, err := fixture.CreateRepoWithCleanup(ctx, repoName)
		require.NoError(t, err, "Failed to create test repository")
		require.NotNil(t, repo, "Repo should not be nil")
		require.Equal(t, repoName, repo.Name, "Repo name should match")
		require.NotZero(t, repo.ID, "Repo ID should not be zero")

		// Set the repo in environment for subsequent commands
		fixture.SetEnv("FORGEJO_REPO", forgejoOwner+"/"+repoName)

		t.Logf("Created test repository: %s (ID: %d)", repo.Name, repo.ID)
	})

	// Phase 2: Issue Lifecycle
	t.Run("Phase2_Issues", func(t *testing.T) {
		t.Run("create_issue", func(t *testing.T) {
			// Create first issue
			output, err := fixture.Run(ctx, "issue", "create", "--title", "Test Issue 1", "--body", "This is test issue 1")
			require.NoError(t, err, "Failed to create issue 1")
			issue1 := fixture.AssertIssueCreated(output, "Test Issue 1")
			issue1Num = issue1.Num
			t.Logf("Created issue #%d", issue1Num)

			// Create second issue
			output, err = fixture.Run(ctx, "issue", "create", "--title", "Test Issue 2", "--body", "This is test issue 2")
			require.NoError(t, err, "Failed to create issue 2")
			issue2 := fixture.AssertIssueCreated(output, "Test Issue 2")
			issue2Num = issue2.Num
			t.Logf("Created issue #%d", issue2Num)
		})

		t.Run("list_issues", func(t *testing.T) {
			output, err := fixture.Run(ctx, "issue", "list")
			require.NoError(t, err, "Failed to list issues")
			issues := AssertIssueCount(t, output, 2)
			t.Logf("Found %d issues", len(issues))
		})

		t.Run("add_labels", func(t *testing.T) {
			// issue label <issue-numbers> --add <labels>
			output, err := fixture.Run(ctx, "issue", "label", fmt.Sprintf("%d", issue1Num), "--add", "bug,enhancement")
			require.NoError(t, err, "Failed to add labels")
			resp := fixture.AssertSuccess(output)
			AssertLabelPresent(t, resp.Labels, "bug")
			AssertLabelPresent(t, resp.Labels, "enhancement")
			t.Logf("Added labels to issue #%d", issue1Num)
		})

		t.Run("add_dependency", func(t *testing.T) {
			// Issue 2 depends on Issue 1: issue deps add <issue> --depends-on <blocker>
			_, err := fixture.Run(ctx, "issue", "deps", "add", fmt.Sprintf("%d", issue2Num), "--depends-on", fmt.Sprintf("%d", issue1Num))
			require.NoError(t, err, "Failed to add dependency")
			t.Logf("Issue #%d now depends on #%d", issue2Num, issue1Num)
		})

		t.Run("add_comment", func(t *testing.T) {
			// issue comment add <issue-number> --body <body>
			output, err := fixture.Run(ctx, "issue", "comment", "add", fmt.Sprintf("%d", issue1Num), "--body", "This is a test comment")
			require.NoError(t, err, "Failed to add comment")
			comment := ParseJSON[shared.CommentResponse](t, output)
			require.NotZero(t, comment.ID, "Comment ID should not be zero")
			require.Equal(t, "This is a test comment", comment.Body)
			require.NotEmpty(t, comment.Author, "Comment should have author")
			t.Logf("Added comment to issue #%d", issue1Num)
		})

		t.Run("view_issue_with_details", func(t *testing.T) {
			// issue view <issue-number> --with-comments
			output, err := fixture.Run(ctx, "issue", "view", fmt.Sprintf("%d", issue1Num), "--with-comments")
			require.NoError(t, err, "Failed to view issue")
			view := ParseJSON[shared.IssueViewResponse](t, output)
			require.Equal(t, issue1Num, view.Num, "Issue number should match")
			require.NotEmpty(t, view.Comments, "Should have comments")
			t.Logf("Viewed issue #%d with %d comments", issue1Num, len(view.Comments))
		})

		t.Run("view_issue_dependencies", func(t *testing.T) {
			// issue view <issue-number> --with-deps
			output, err := fixture.Run(ctx, "issue", "view", fmt.Sprintf("%d", issue2Num), "--with-deps")
			require.NoError(t, err, "Failed to view issue with deps")
			view := ParseJSON[shared.IssueViewResponse](t, output)
			require.Equal(t, issue2Num, view.Num, "Issue number should match")
			require.NotNil(t, view.Dependencies, "Should have dependencies")
			AssertDependencyBlockedBy(t, view.Dependencies, issue1Num)
			t.Logf("Issue #%d is blocked by #%d", issue2Num, issue1Num)
		})
	})

	// Phase 3: Label Operations
	t.Run("Phase3_Labels", func(t *testing.T) {
		t.Run("remove_label", func(t *testing.T) {
			// issue label <issue-numbers> --remove <labels>
			output, err := fixture.Run(ctx, "issue", "label", fmt.Sprintf("%d", issue1Num), "--remove", "bug")
			require.NoError(t, err, "Failed to remove label")
			resp := fixture.AssertSuccess(output)
			AssertLabelAbsent(t, resp.Labels, "bug")
			AssertLabelPresent(t, resp.Labels, "enhancement")
			t.Logf("Removed 'bug' label from issue #%d", issue1Num)
		})

		t.Run("set_labels", func(t *testing.T) {
			// issue label <issue-numbers> --set <labels> - replaces all existing labels
			output, err := fixture.Run(ctx, "issue", "label", fmt.Sprintf("%d", issue1Num), "--set", "documentation,priority")
			require.NoError(t, err, "Failed to set labels")
			resp := fixture.AssertSuccess(output)
			AssertLabelsMatch(t, resp.Labels, []string{"documentation", "priority"})
			t.Logf("Set labels on issue #%d", issue1Num)
		})

		t.Run("label_transition", func(t *testing.T) {
			// issue label <issue-numbers> --from <label> --to <label> - atomic transition
			output, err := fixture.Run(ctx, "issue", "label", fmt.Sprintf("%d", issue1Num), "--from", "priority", "--to", "ready")
			require.NoError(t, err, "Failed to transition label")
			resp := fixture.AssertSuccess(output)
			AssertLabelAbsent(t, resp.Labels, "priority")
			AssertLabelPresent(t, resp.Labels, "ready")
			t.Logf("Transitioned label on issue #%d: priority -> ready", issue1Num)
		})
	})

	// Phase 4: PR Lifecycle
	t.Run("Phase4_PRs", func(t *testing.T) {
		var branchName string
		var prNum int64

		t.Run("create_branch", func(t *testing.T) {
			// branch create <branch-name>
			branchName = "test-feature-branch"
			output, err := fixture.Run(ctx, "branch", "create", branchName)
			require.NoError(t, err, "Failed to create branch")
			branch := ParseJSON[BranchResponse](t, output)
			require.Equal(t, branchName, branch.Name)
			t.Logf("Created branch: %s", branchName)

			// Give the branch a real commit: `branch create` forks main
			// without changes, and Forgejo refuses to merge a PR with an
			// empty diff (405 "Please try again later"). See #163.
			require.NoError(t, fixture.CommitFileToBranch(ctx, "feature.txt", "feature content for merge test\n", branchName),
				"Failed to commit feature file to branch")
		})

		t.Run("create_pr", func(t *testing.T) {
			output, err := fixture.Run(ctx, "pr", "create", "--title", "Test PR", "--body", "This is a test PR", "--head", branchName, "--base", "main")
			require.NoError(t, err, "Failed to create PR")
			pr := AssertPRCreated(t, output, "Test PR")
			prNum = pr.Num
			t.Logf("Created PR #%d", prNum)
		})

		t.Run("list_prs", func(t *testing.T) {
			output, err := fixture.Run(ctx, "pr", "list")
			require.NoError(t, err, "Failed to list PRs")
			prs := AssertPRCount(t, output, 1)
			t.Logf("Found %d PRs", len(prs))
		})

		t.Run("add_pr_labels", func(t *testing.T) {
			// pr label <pr-numbers> --add <labels>
			output, err := fixture.Run(ctx, "pr", "label", fmt.Sprintf("%d", prNum), "--add", "review,feature")
			require.NoError(t, err, "Failed to add PR labels")
			resp := fixture.AssertSuccess(output)
			AssertLabelPresent(t, resp.Labels, "review")
			AssertLabelPresent(t, resp.Labels, "feature")
			t.Logf("Added labels to PR #%d", prNum)
		})

		t.Run("remove_pr_label", func(t *testing.T) {
			// pr label <pr-numbers> --remove <labels>
			output, err := fixture.Run(ctx, "pr", "label", fmt.Sprintf("%d", prNum), "--remove", "review")
			require.NoError(t, err, "Failed to remove PR label")
			resp := fixture.AssertSuccess(output)
			AssertLabelAbsent(t, resp.Labels, "review")
			AssertLabelPresent(t, resp.Labels, "feature")
			t.Logf("Removed 'review' label from PR #%d", prNum)
		})

		t.Run("view_pr_with_details", func(t *testing.T) {
			// pr view <pr-number>
			output, err := fixture.Run(ctx, "pr", "view", fmt.Sprintf("%d", prNum))
			require.NoError(t, err, "Failed to view PR")
			view := ParseJSON[shared.PRViewResponse](t, output)
			require.Equal(t, prNum, view.Num, "PR number should match")
			t.Logf("Viewed PR #%d", prNum)
		})

		t.Run("add_pr_comment", func(t *testing.T) {
			// pr comment <pr-number> --body <body>
			output, err := fixture.Run(ctx, "pr", "comment", fmt.Sprintf("%d", prNum), "--body", "This is a PR comment")
			require.NoError(t, err, "Failed to add PR comment")
			comment := ParseJSON[shared.CommentResponse](t, output)
			require.NotZero(t, comment.ID, "Comment ID should not be zero")
			t.Logf("Added comment to PR #%d", prNum)
		})

		t.Run("merge_pr", func(t *testing.T) {
			// Forgejo computes PR mergeability asynchronously. A freshly-created PR
			// can report mergeable=false until that check completes; the merge
			// command's safety check would then race it and block with "merge
			// conflicts". Poll until mergeable before merging. See #103.
			mergeable := false
			mergeDeadline := time.Now().Add(15 * time.Second)
			for time.Now().Before(mergeDeadline) && ctx.Err() == nil {
				viewOut, viewErr := fixture.Run(ctx, "pr", "view", fmt.Sprintf("%d", prNum))
				if viewErr != nil {
					t.Logf("poll pr view #%d: %v", prNum, viewErr)
				} else if v := ParseJSON[shared.PRViewResponse](t, viewOut); v.Mergeable {
					mergeable = true
					break
				}
				select {
				case <-ctx.Done():
				case <-time.After(500 * time.Millisecond):
				}
			}
			// Fail explicitly if the poll budget was exhausted — otherwise the merge
			// below would fail with the same "merge conflicts" message this avoids.
			require.True(t, mergeable, "PR #%d did not report mergeable within 15s", prNum)

			// pr merge <pr-number>
			output, err := fixture.Run(ctx, "pr", "merge", fmt.Sprintf("%d", prNum))
			require.NoError(t, err, "Failed to merge PR")
			fixture.AssertSuccess(output)
			t.Logf("Merged PR #%d", prNum)
		})
	})
}
