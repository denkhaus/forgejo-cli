# Integration Tests Design

**Date:** 2026-03-08
**Status:** Approved
**Goal:** Create integration tests for forgejo-cli that verify all commands against a real Forgejo instance without interfering with production repos

## Overview

Pure Go integration tests using `testing.T` that execute the full CLI lifecycle against a dedicated test repository. Tests use build tags to isolate from unit tests and environment variables for authentication.

## Test Architecture

### File Structure
```
tests/integration/
├── integration_test.go      # Main test entry point (TestLoginCommand, TestFullLifecycle)
├── fixture.go               # Test fixture setup/teardown, repo management
├── client.go                # CLI execution wrapper (runs forgejo-cli binary)
├── types.go                 # Response structures matching CLI JSON output
└── assertions.go            # Custom assertions for CLI output parsing
```

### Build Tag
All files use `//go:build integration` to exclude from regular test runs.

### Environment Variables Required
```bash
FORGEJO_URL      # e.g., https://codeberg.org
FORGEJO_TOKEN    # API token with repo:create, repo:delete, issue, PR permissions
FORGEJO_OWNER    # Your username (repo owner)
```

### Test Repo Naming
```
forgejo-cli-test-{unix_timestamp}
```
Example: `forgejo-cli-test-1741459200`

### Execution
```bash
# Run integration tests
go test -tags=integration ./tests/integration/...

# Run with verbose output
go test -tags=integration -v ./tests/integration/...
```

## Test Suite Structure

### Two Test Functions

#### TestLoginCommand
Isolated test for `forgejo auth login` flow:
- Verifies URL validation
- Verifies token validation
- Verifies credential storage
- Uses env vars but does NOT store credentials permanently
- Cleanup: Removes any stored credentials after test

#### TestFullLifecycle
Full workflow using env vars (not stored credentials):

| Phase | Commands | Cleanup Order |
|-------|----------|---------------|
| **Setup** | Create test repo | Registered in `t.Cleanup()` for deletion |
| **Issues** | create, list, view, update, comment, deps | - |
| **Labels** | add, remove, set, transition | - |
| **PRs** | create, list, view, comment, merge | - |
| **Teardown** | Delete test repo | Always runs via `t.Cleanup()` |

## Response Types

Matching CLI semi-compact output format:

```go
type IssueResponse struct {
    Num    int64    `json:"num"`
    Title  string   `json:"title"`
    State  string   `json:"state"`
    Labels []string `json:"labels,omitempty"`
    Body   string   `json:"body,omitempty"`
}

type PRResponse struct {
    Num       int64    `json:"num"`
    Title     string   `json:"title"`
    State     string   `json:"state"`
    Mergeable bool     `json:"mergeable"`
    Labels    []string `json:"labels,omitempty"`
    Files     []File   `json:"files,omitempty"`
    Commits   []Commit `json:"commits,omitempty"`
}

type SuccessResponse struct {
    Status  string   `json:"status"`
    Action  string   `json:"action,omitempty"`
    Message string   `json:"message,omitempty"`
    Num     int64    `json:"num,omitempty"`
    Labels  []string `json:"labels,omitempty"`
}
```

## Cleanup Strategy

- **Always cleanup** using `t.Cleanup()` to register repo deletion
- Cleanup attempts to run even on test failure
- No orphaned test repos accumulate

## TDD Implementation Approach

1. Write test for one command (e.g., `RepoCreate`)
2. Run test → fails (CLI method doesn't exist)
3. Implement CLI wrapper method
4. Run test → passes
5. Repeat for next command

## Test Phases Detail

### Phase 1: Repository Setup
```go
repo, err := cli.RepoCreate(ctx, "forgejo-cli-test-"+timestamp())
require.NoError(t, err)
t.Cleanup(func() { cli.RepoDelete(ctx, repo.Name) })
```

### Phase 2: Issue Lifecycle
- Create issues
- List and verify count
- Add labels to issues
- Add issue dependencies
- Comment on issues
- View issue with comments and deps

### Phase 3: Label Operations
- Add labels
- Remove labels
- Set labels (replace all)
- Atomic label transition (--from X --to Y)

### Phase 4: PR Lifecycle
- Create branch
- Create PR
- View PR with files, commits, comments
- Add labels to PR
- Merge PR (if applicable)

## Success Criteria

- All CLI commands verified against real Forgejo API
- Tests run in isolation without affecting production repos
- Cleanup always executes, no orphaned resources
- Tests pass reliably in CI environment
- Full lifecycle covered: login → repo → issues → labels → PRs → cleanup
