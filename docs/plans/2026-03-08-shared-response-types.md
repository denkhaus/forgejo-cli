# Shared Response Types Implementation Plan

**Goal:** Consolidate duplicated type definitions between CLI commands and integration tests into shared response DTO in `internal/shared/responses.go`, eliminating maintenance burden and risk of mismatch.

**Architecture:** Create shared response types in `internal/shared/responses.go`. Commands construct typed responses using `Print()` method, tests import same types. parse output using `ParseJSON[T]()`. Helper functions convert SDK models to response types.
**Tech Stack:** Go, urfave CLI v3, JSON output

---

## Task 1: Create Response Types File

**Files:**
- Create: `internal/shared/responses.go`

**Step 1: Write the response types file with imports andtime and SDK model imports**
```go
// internal/shared/responses.go
package shared

import (
	 "time"

    "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// IssueListItem represents an issue in CLI output for issue list/view commands.
type IssueListItem struct {
    Num       int64    `json:"num"`
    Title     string   `json:"title"`
    State     string   `json:"state"`
    Labels    []string `json:"labels,omitempty"`
    Author    string   `json:"author,omitempty"`
    Assignee  string   `json:"assignee,omitempty"`
    Milestone string   `json:"milestone,omitempty"`
    Created   string   `json:"created,omitempty"`
    Updated   string   `json:"updated,omitempty"`
    Body      string   `json:"body,omitempty"`
}
```

**Step 2: Write helper function MapIssueToSlice**
```go
func MapIssueToSlice(issues []*models.Issue) []IssueListItem {
    result := make([]IssueListItem, 0, len(issues))
    for i := range issues {
        item := IssueListItem{
            Num:       issue.Index,
            Title:     issue.Title,
            State:     string(issue.State),
            Labels:    shared.Labels2LabelNames(issue.Labels),
            Author:    issue.User.UserName,
            Assignee:  "",
            Milestone: "",
            Created:  issue.Created.String(),
            Updated:  issue.Updated.String(),
            Body:      issue.Body,
        }
        if issue.Assignee != nil {
            item.Assignee = issue.Assignee.UserName
        }
        if issue.Milestone != nil {
            item.Milestone = issue.Milestone.Title
        }
        if !issue.Created.IsZero() {
            item.Created = issue.Created.String()
        }
        if !issue.Updated.IsZero() {
            item.Updated = issue.Updated.String()
        }
        if issue.Body != "" {
            item.Body = issue.Body
        }
        if issue.User != nil && issue.User.UserName != "" {
            item.Author = issue.User.UserName
        }

        result = append(result, item)
    }

    return result,}
```

**Step 3: Write unit tests for MapIssueToSlice**
```go
// File: tests/integration/assertions_test.go
func TestMapIssueToSlice(t *testing.T, issues []*models.Issue) []shared.IssueListItem {
    expectedMin := len(issues), "Expected at least %d issues, got %d",}
    assert.Equal(t, expectedMin, len(issues))
}
```

**Step 4: Write unit tests for MapIssueToSlice**
```go
// File: tests/integration/assertions_test.go
func TestMapIssueToSlice(t *testing.T, issues []*models.Issue) []shared.IssueListItem {
    expectedMin := len(issues), "Expected at least %d issues, got %d",}
    assert.Equal(t, expectedMin, len(issues))
}
```

**Step 5: Commit**
```bash
git add internal/shared/responses.go tests/integration/assertions_test.go
git commit -m "feat: add shared response types and MapIssueToSlice helper"
```

---

## Task 2: Update output service to use response types

**Files:**
- Modify: `internal/output/service.go:70-152`
- Replace local `IssueCompact` and `PRCompact` structs with `shared.IssueListItem` and `shared.PRListItem`
- Update `PrintIssues` to use the new types

- Update `PrintPullRequests` to use new types

**Step 1: Write tests to PrintIssues output**
```go
// File: tests/integration/output/service_test.go
func TestPrintIssues(t *testing.T) {
    issues := []*models.Issue{
        expected := []shared.IssueListItem
        if len(issues) == 0 {
        t.Fatalf("Expected at least 1 issue, got %d", len(issues))
    }

    issues := MapIssueToSlice(issues)
    outputSvc := di.MustInvoke[output.OutputService](ctx)
    if err := nil {
        t.Fatal(err)
    }

    return outputSvc.PrintIssues(issues)
}
```

**Step 2: Run test to verify it passes**
```bash
go test ./internal/output/...
```
Expected: PASS

**Step 3: Commit**
```bash
git add internal/shared/responses.go internal/output/service.go tests/integration/assertions_test.go
git commit -m "feat: add shared IssueListItem and IssueListItem types and MapIssueToSlice helper

```

---

## Task 3: Update output service to use PR response types

**Files:**
- Modify: `internal/output/service.go:111-152`

Replace local `PRCompact` struct with `shared.PRListItem` and update `PrintPullRequests` to use `shared.PRListItem`:

**Step 1: Write tests for PrintPullRequests output**
```go
// File: tests/integration/output/service_test.go
func TestPrintPullRequests(t *testing.T) {
    prs := []*models.PullRequest{
    expected := []shared.PRListItem
    if len(prs) == 0 {
        t.Fatalf("Expected at least 1 PR, got %d", len(prs))
    }

    prs := MapPullRequestsToSlice(prs)
    outputSvc := di.MustInvoke[output.OutputService](ctx)
    if err != nil {
        t.Fatal(err)
    }

    return outputSvc.PrintPullRequests(prs)
}
```

**Step 2: Run test to verify it passes**
```bash
go test ./internal/output/...
```
Expected: PASS

**Step 3: Commit**
```bash
git add internal/shared/responses.go internal/output/service.go tests/integration/assertions_test.go
git commit -m "feat: add shared PRListItem types and update output service PrintIssues/PrintPullRequests"
```

---

## Task 4: Update issue view command to use response types
**Files:**
- Modify: `commands/issue/view.go:64-96`
- Replace `map[string]any` with typed struct
- Update `printIssueView` function signature

- Update imports

**Step 1: Write tests for printIssueView output**
```go
// File: tests/integration/assertions_test.go
func TestPrintIssueView(t *testing.T) {
    output := `{"num": 123, "title": "Test Issue", "state": "open"}`
    outputSvc := di.MustInvoke[output.OutputService](ctx)
    if err := nil {
        t.Fatal(err)
    }

    return outputSvc.PrintIssueView(output)
}
```

**Step 2: Run test to verify it passes**
```bash
go test ./internal/output/...
```
Expected: FAIL - missing IssueViewResponse import

**Step 3: Write minimal implementation in printIssueView**
```go
// File: internal/output/service.go:64-96
func (p *outputImpl) printIssueView(output string) error {
    // Parse JSON to extract fields for comparison
    var resp shared.IssueViewResponse
    if err := json.Unmarshal([]byte(output), &resp); err != nil {
        return err
    }

    // Verify fields match
    if resp.Num != 123 {
        return fmt.Errorf("expected Num=123, got %d", resp.Num)
    }
    if resp.Title != "Test Issue" {
        return fmt.Errorf("expected Title 'Test Issue', got %s", resp.Title)
    }
    if resp.State != "open" {
        return fmt.Errorf("expected State 'open', got %s", resp.State)
    }
    return nil
}
```

**Step 4: Run test to verify it passes**
```bash
go test ./internal/output/...
```
Expected: PASS

**Step 5: Commit**
```bash
git add internal/shared/responses.go internal/output/service.go tests/integration/assertions_test.go
git commit -m "feat: update issue view to use shared.IssueViewResponse"
```

---

## Task 5: Update PR view command to use response types
**Files:**
- Modify: `commands/pr/view.go:74-124`
- Replace `map[string]any` with typed struct
- Update `printPRView` function signature

- Update imports

**Step 1: Write tests for printPRView output**
```go
// File: tests/integration/assertions_test.go
func TestPrintPRView(t *testing.T) {
    output := `{"num": 456, "title": "Test PR", "state": "open", "merged": true, "mergeable": true, "author": "testuser"}`
    outputSvc := di.MustInvoke[output.OutputService](ctx)
    if err != nil {
        t.Fatal(err)
    }

    return outputSvc.PrintPRView(output)
}
```

**Step 2: Run test to verify it passes**
```bash
go test ./internal/output/...
`` }
Expected: FAIL - missing PRViewResponse import

**Step 3: Write minimal implementation in printPRView**
```go
// File: internal/output/service.go:124-152
func (p *outputImpl) printPRView(output string) error {
    var resp shared.PRViewResponse
    if err := json.Unmarshal([]byte(output), &resp); err != nil {
        return err
    }

    if resp.Num != 456 {
        return fmt.Errorf("expected Num=456, got %d", resp.Num)
    }
    if resp.Title != "Test PR" {
        return fmt.Errorf("expected Title 'Test PR', got %s", resp.Title)
    }
    if resp.Merged != true {
        return fmt.Errorf("expected Merged=true, got %v", resp.Merged)
    }
    if resp.Mergeable != true {
        return fmt.Errorf("expected Mergeable=true, got %v", resp.Mergeable)
    }
    if resp.Author != "testuser" {
        return fmt.Errorf("expected Author=testuser, got %s", resp.Author)
    }
    return nil
}
```

**Step 4: Run test to verify it passes**
```bash
go test ./internal/output/...
`` }
Expected: PASS

**Step 5: Commit**
```bash
git add internal/shared/responses.go internal/output/service.go tests/integration/assertions_test.go
git commit -m "feat: update PR view to use shared.PRViewResponse"
```

---

## Task 6: Update issue/pr label commands to use response types
**Files:**
- Modify: `commands/issue/label.go:130-135, 167-175`
- Modify: `commands/pr/label.go:130-135, 167-175`

**Step 1: Update issue label command to use LabelOperationResponse**
```go
// commands/issue/label.go:130-135
result := map[string]any{
    "status": "success",
    "action": "set",
    "num":    index,
    "labels": shared.Labels2LabelNames(result),
}

// Replace with:
result := shared.LabelOperationResponse{
    Status: "success",
    Action: "set",
    Num:    index,
    Labels: shared.Labels2LabelNames(result),
}
```

**Step 2: Update atomic transition in issue label**
```go
// commands/issue/label.go:167-175
results = append(results, map[string]any{
    "status":  "success",
    "action":  "transition",
    "from":    fromLabel,
    "to":      toLabel,
    "num":     index,
    "labels":  shared.Labels2LabelNames(result),
    "message": fmt.Sprintf("Transitioned label from '%s' to '%s'", fromLabel, toLabel),
})

// Replace with:
results = append(results, shared.LabelOperationResponse{
    Status:  "success",
    Action:  "transition",
    From:    fromLabel,
    To:      toLabel,
    Num:     index,
    Labels:  shared.Labels2LabelNames(result),
    Message: fmt.Sprintf("Transitioned label from '%s' to '%s'", fromLabel, toLabel),
})
```

**Step 3: Update batch operation in issue label**
```go
// commands/issue/label.go:239-254
result := map[string]any{
    "status": "success",
    "num":    index,
    "labels": currentLabels,
}

// Replace with:
result := shared.LabelOperationResponse{
    Status:  "success",
    Num:    index,
    Labels: currentLabels,
}
```

**Step 4: Update imports**
```go
// commands/issue/label.go:130-139, 167-175, 239-254
// Add shared import, update variable declarations
```

**Step 5: Update PR label command similarly**
```go
// commands/pr/label.go:130-135, 167-175, 239-254
// Same changes as issue label command
```

**Step 6: Run unit tests for label commands**
```bash
go test ./commands/issue/label_test.go ./commands/pr/label_test.go
```
Expected: PASS

**Step 7: Commit**
```bash
git add internal/shared/responses.go commands/issue/label.go commands/pr/label.go
git commit -m "feat: update label commands to use LabelOperationResponse"
```

---

## Task 7: Update integration tests to use shared types
**Files:**
- Modify: `tests/integration/types.go` (delete response types)
- Modify: `tests/integration/assertions.go` (update imports)

- Modify: `tests/integration/integration_test.go` (update type references)
- Modify: `tests/integration/fixture_test.go` (update type references)

**Step 1: Update assertions.go to use shared types**
```go
// tests/integration/assertions.go:14-21
import (
    "encoding/json"
    "strings"
    "testing"

    "github.com/stretchr/testify/require"
)

// Replace with:
import (
    "encoding/json"
    "strings"
    "testing"

    "github.com/stretchr/testify/require"
    "github.com/denkhaus/forgejo-cli/internal/shared"
)
```

**Step 2: Update AssertIssueCreated to use shared type**
```go
// tests/integration/assertions.go:47-64
func AssertIssueCreated(t *testing.T, output string, expectedTitle string) IssueResponse {
    // Keep parsing as create response (has "number" field)
    var createResp shared.IssueCreateResponse
    if err := json.Unmarshal([]byte(output), &createResp); err == nil && createResp.Number > 0 {
        return shared.IssueResponse{
            Num:   createResp.Number,
            Title: createResp.Title,
            State: createResp.State,
            Body:  createResp.Body,
        }
    }
    // Fallback to standard issue response (has "num" field)
    issue := ParseJSON[shared.IssueListItem](t, output)
    require.NotZero(t, issue.Num, "Issue number should not be zero")
    require.Equal(t, expectedTitle, issue.Title, "Issue title mismatch")
    require.Equal(t, "open", strings.ToLower(issue.State), "Issue should be open")
    return issue
}
```

**Step 3: Update AssertPRCreated to use shared type**
```go
// tests/integration/assertions.go:68-90
func AssertPRCreated(t *testing.T, output string, expectedTitle string) PRResponse {
    // Keep parsing as create response (has "number" field from SDK)
    var createResp shared.PRCreateResponse
    if err := json.Unmarshal([]byte(output), &createResp); err == nil && createResp.Number > 0 {
        return shared.PRResponse{
            Num:        createResp.Number,
            Title:      createResp.Title,
            State:      createResp.State,
            Body:       createResp.Body,
            Mergeable:  createResp.Mergeable,
            Merged:     createResp.HasMerged,
            Labels:     createResp.Labels,
            BaseBranch: createResp.BaseBranch,
            HeadBranch: createResp.HeadBranch,
        }
    }
    // Fallback to standard PR response (has "num" field)
    pr := ParseJSON[shared.PRListItem](t, output)
    require.NotZero(t, pr.Num, "PR number should not be zero")
    require.Equal(t, expectedTitle, pr.Title, "PR title mismatch")
    return pr
}
```

**Step 4: Update AssertIssueCount to use shared type**
```go
// tests/integration/assertions.go:102-107
func AssertIssueCount(t *testing.T, output string, expectedMin int) IssueListResponse {
    t.Helper()
    issues := ParseJSONArray[shared.IssueListItem](t, output)
    require.GreaterOrEqual(t, len(issues), expectedMin, "Expected at least %d issues, got %d", len(issues))
    return issues
}
```

**Step 5: Update AssertPRCount to use shared type**
```go
// tests/integration/assertions.go:110-115
func AssertPRCount(t *testing.T, output string, expectedMin int) PRListResponse {
    t.Helper()
    prs := ParseJSONArray[shared.PRListItem](t, output)
    require.GreaterOrEqual(t, len(prs), expectedMin, "Expected at least %d PRs, got %d", len(prs))
    return prs
}
```

**Step 6: Update AssertRepoCreated to use shared type**
```go
// tests/integration/assertions.go:93-99
func AssertRepoCreated(t *testing.T, output string, expectedName string) RepoResponse {
    t.Helper()
    repo := ParseJSON[shared.RepoResponse](t, output)
    require.NotZero(t, repo.ID, "Repo ID should not be zero")
    require.Equal(t, expectedName, repo.Name, "Repo name mismatch")
    return repo
}
```

**Step 7: Update other assertions to use shared types**
```go
// tests/integration/assertions.go:117-145, 148-157

// Update to use shared.DependenciesResponse, shared.CommentResponse, etc.
```

**Step 8: Update types.go to remove response types, keep helpers only**
```go
// tests/integration/types.go

// DELETE types:
// - IssueCreateResponse (use shared.IssueCreateResponse)
// - IssueResponse (use shared.IssueListItem)
// - IssueListResponse (use []shared.IssueListItem)
// - PRCreateResponse (use shared.PRCreateResponse)
// - PRResponse (use shared.PRListItem)
// - PRListResponse (use []shared.PRListItem)
// - RepoResponse (use shared.RepoResponse)
// - SuccessResponse (use shared.LabelOperationResponse)
// - SuccessResponses (use []shared.LabelOperationResponse)
// - ErrorResponse (use shared.ErrorResponse)
// - CommentResponse (use shared.CommentResponse)
// - UserObject (use shared.UserObject or inline in CommentResponse)
// - BranchResponse (use shared.BranchResponse)
// - DependenciesResponse (use shared.DependenciesResponse)
// - IssueDetailedResponse (use shared.IssueViewResponse)
// - PRDetailedResponse (use shared.PRViewResponse)
// - CommitResponse (use shared.CommitResponse)
// - FileResponse (use shared.FileResponse)

// KEEP:
// - ParseSuccessResponse helper function
```

**Step 9: Update integration_test.go to use shared types**
```go
// tests/integration/integration_test.go:151, 162, 256

// Update imports and type references
// Change CommentResponse to shared.CommentResponse
// Change IssueDetailedResponse to shared.IssueViewResponse
// Change PRDetailedResponse to shared.PRViewResponse
```

**Step 10: Update fixture_test.go to use shared types**
```go
// tests/integration/fixture_test.go

// Update any type references to use shared types
```

**Step 11: Run all tests to verify everything works**
```bash
go test ./tests/integration/...
go test ./internal/output/...
go test ./internal/shared/...
```
Expected: PASS

**Step 12: Commit**
```bash
git add tests/integration/types.go tests/integration/assertions.go tests/integration/integration_test.go tests/integration/fixture_test.go internal/shared/responses.go internal/output/service.go
git commit -m "refactor: migrate integration tests to use shared response types"
```

---

## Task 8: Clean up - Remove unused test types file
**Files:**
- Delete: `tests/integration/types.go` (all types moved to shared package)

**Step 1: Verify types.go only contains helpers**
```bash
# Check if types.go only has ParseSuccessResponse helper
cat tests/integration/types.go
# If it contains response types, they should have been migrated
```

**Step 2: Delete or simplify types.go**
```go
// If types.go only contains ParseSuccessResponse, keep it
// If it's empty or only had response types, delete it
```

**Step 3: Run tests to verify**
```bash
go test ./tests/integration/...
```
Expected: PASS

**Step 4: Commit**
```bash
git add tests/integration/types.go
git commit -m "refactor: remove duplicated response types from test package"
```

---

## Verification

After all tasks complete:
```bash
# Run all tests
go test ./...

# Run linter
golangci-lint run

# Build the binary
go build ./...
```
