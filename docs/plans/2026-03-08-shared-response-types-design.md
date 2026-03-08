# Shared Response Types Design

**Date:** 2026-03-08
**Status:** Approved
**Problem:** Duplicated type definitions between CLI commands and integration tests create maintenance burden and risk of mismatch.

## Summary

Create shared response DTOs in `internal/shared/responses.go` that both CLI commands and integration tests use. This eliminates duplication, provides compile-time safety, and ensures CLI output and test parsing stay in sync.

## Current State

- **`internal/shared/types.go`** - Internal types for service layer (`IssueDetailed`, `PRDetailed`)
- **`tests/integration/types.go`** - 18+ response types for parsing CLI output
- **CLI commands** - Build responses using `map[string]any{}` with string keys

## Proposed Solution

### Response Type Definitions

Create `internal/shared/responses.go`:

```go
package shared

// IssueViewResponse is the CLI output for issue view command.
type IssueViewResponse struct {
    Num    int64    `json:"num"`
    Title  string   `json:"title"`
    State  string   `json:"state"`
    Body   string   `json:"body,omitempty"`
    Labels []string `json:"labels,omitempty"`
    Author string   `json:"author,omitempty"`

    // Optional details
    Comments     []CommentResponse     `json:"comments,omitempty"`
    Dependencies *DependenciesResponse `json:"deps,omitempty"`
}

// IssueListResponse is the CLI output for issue list command.
type IssueListResponse []IssueViewResponse

// CommentResponse represents a comment in CLI output.
type CommentResponse struct {
    ID        int64  `json:"id"`
    Body      string `json:"body"`
    Author    string `json:"author,omitempty"`
    CreatedAt string `json:"created_at,omitempty"`
}

// PRViewResponse is the CLI output for PR view command.
type PRViewResponse struct {
    Num        int64    `json:"num"`
    Title      string   `json:"title"`
    State      string   `json:"state"`
    Body       string   `json:"body,omitempty"`
    Merged     bool     `json:"merged"`
    Mergeable  bool     `json:"mergeable"`
    Author     string   `json:"author,omitempty"`
    Head       string   `json:"head,omitempty"`
    Base       string   `json:"base,omitempty"`
    Labels     []string `json:"labels,omitempty"`

    // Optional details
    Commits  []CommitResponse  `json:"commits,omitempty"`
    Files    []FileResponse    `json:"files,omitempty"`
    Comments []CommentResponse `json:"comments,omitempty"`
    Reviews  *ReviewSummary    `json:"reviews,omitempty"`
}

// PRListResponse is the CLI output for PR list command.
type PRListResponse []PRViewResponse

// CommitResponse represents a commit in CLI output.
type CommitResponse struct {
    SHA     string `json:"sha,omitempty"`
    Message string `json:"message,omitempty"`
    Author  string `json:"author,omitempty"`
}

// FileResponse represents a changed file in CLI output.
type FileResponse struct {
    Filename  string `json:"filename"`
    Status    string `json:"status,omitempty"`
    Additions int    `json:"additions,omitempty"`
    Deletions int    `json:"deletions,omitempty"`
}

// DependenciesResponse represents issue dependencies.
type DependenciesResponse struct {
    BlockedBy []int64 `json:"blocked_by"`
    Blocking  []int64 `json:"blocking"`
}

// SuccessResponse is the CLI output for success messages.
type SuccessResponse struct {
    Status  string   `json:"status"`
    Message string   `json:"message,omitempty"`
    Action  string   `json:"action,omitempty"`
    Num     int64    `json:"num,omitempty"`
    Labels  []string `json:"labels,omitempty"`
}

// ErrorResponse is the CLI output for errors.
type ErrorResponse struct {
    Error string `json:"error"`
}

// BranchResponse is the CLI output for branch commands.
type BranchResponse struct {
    Name      string `json:"name"`
    CommitID  string `json:"commit_id,omitempty"`
    Protected bool   `json:"protected,omitempty"`
}

// RepoResponse is the CLI output for repo commands.
type RepoResponse struct {
    ID       int64  `json:"id"`
    Name     string `json:"name"`
    FullName string `json:"full_name"`
    Owner    string `json:"owner,omitempty"`
}
```

### Helper Functions

Add conversion helpers to `internal/shared/responses.go`:

```go
// MapComments converts SDK comments to response comments.
func MapComments(comments []*models.Comment) []CommentResponse {
    result := make([]CommentResponse, len(comments))
    for i, c := range comments {
        result[i] = CommentResponse{
            ID:        c.ID,
            Body:      c.Body,
            Author:    c.User.UserName,
            CreatedAt: c.CreatedAt.Format(time.RFC3339),
        }
    }
    return result
}

// MapCommits converts SDK commits to response commits.
func MapCommits(commits []*models.Commit) []CommitResponse {
    // ...
}
```

### CLI Command Changes

Replace `map[string]any{}` with typed structs:

```go
// Before
result := map[string]any{
    "num":    detailed.Issue.Index,
    "title":  detailed.Issue.Title,
}

// After
result := shared.IssueViewResponse{
    Num:   detailed.Issue.Index,
    Title: detailed.Issue.Title,
}
```

### Test Changes

Import shared types instead of defining duplicates:

```go
// Before
var resp IssueResponse

// After
var resp shared.IssueViewResponse
```

## Migration Strategy

### Phase 1: Create Types (No Behavior Change)
1. Create `internal/shared/responses.go` with all response types
2. Add helper functions for SDK→Response conversion
3. No changes to commands or tests

### Phase 2: Migrate One Command at a Time
1. Update command to use struct
2. Update integration tests to use shared type
3. Run tests, verify output unchanged
4. Repeat for next command

### Phase 3: Cleanup
1. Delete `tests/integration/types.go`
2. Remove unused code

### Migration Order
1. `issue view` → `IssueViewResponse`
2. `issue list` → `IssueListResponse`
3. `pr view` → `PRViewResponse`
4. `pr list` → `PRListResponse`
5. `issue create` → raw SDK output (keep as-is)
6. `pr create` → raw SDK output (keep as-is)
7. Comment commands
8. Branch commands
9. Repo commands
10. Success/error responses

## Benefits

| Concern | Solution |
|---------|----------|
| Maintenance burden | Single source of truth |
| Risk of mismatch | Compile-time type safety |
| Refactoring ease | IDE autocomplete and rename support |
| Documentation | Self-documenting struct fields |

## Scope Estimate

- ~10-12 response types to define
- ~12-15 command files to update
- Low risk - each command migrated independently
