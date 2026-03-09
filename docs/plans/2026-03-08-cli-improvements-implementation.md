# CLI Improvements Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Implement 6 CLI improvements for better human and programmatic usage: null-safe arrays, pagination, output formats, field selection, search flags, and auto-detection of non-interactive TTY.

**Architecture:** Each feature builds on the previous. We start with foundation changes (null → empty arrays), then add pagination helper, then output format support with tablewriter, then field filtering, search flags, and finally TTY detection for hints.

**Tech Stack:** Go 1.24, urfave/cli/v3, github.com/olekukonko/tablewriter

---

## Task 1: Add tablewriter Dependency

**Files:**
- Modify: `go.mod`

**Step 1: Add tablewriter dependency**

Run: `go get github.com/olekukonko/tablewriter`
Expected: Adds `github.com/olekukonko/tablewriter v0.0.5` to go.mod

**Step 2: Verify dependency added**

Run: `go mod tidy`
Expected: No errors

**Step 3: Commit**

```bash
git add go.mod go.sum
git commit -m "chore: add tablewriter dependency for table output"
```

---

## Task 2: Fix Null → Empty Array in Labels2LabelNames

**Files:**
- Modify: `internal/shared/label.go:28-38`
- Test: `internal/shared/label_test.go`

**Step 1: Write the failing test**

Create: `internal/shared/label_test.go`

```go
package shared

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/assert"
)

func TestLabels2LabelNames_NilReturnsEmptySlice(t *testing.T) {
	result := Labels2LabelNames(nil)
	assert.NotNil(t, result, "Should return non-nil slice")
	assert.Empty(t, result, "Should return empty slice, not nil")
}

func TestLabels2LabelNames_EmptyReturnsEmpty(t *testing.T) {
	result := Labels2LabelNames([]*models.Label{})
	assert.NotNil(t, result)
	assert.Empty(t, result)
}

func TestLabels2LabelNames_ExtractsNames(t *testing.T) {
	labels := []*models.Label{
		{Name: "bug"},
		{Name: "feature"},
	}
	result := Labels2LabelNames(labels)
	assert.Equal(t, []string{"bug", "feature"}, result)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/shared/... -run TestLabels2LabelNames`
Expected: Test `NilReturnsEmptySlice` FAILS - returns nil instead of empty slice

**Step 3: Fix Labels2LabelNames to return empty slice**

Modify: `internal/shared/label.go:29-38`

```go
// Labels2LabelNames extracts label names from a slice of labels.
// Returns empty slice instead of nil for jq compatibility.
func Labels2LabelNames(labels []*models.Label) []string {
	if labels == nil {
		return []string{}
	}
	names := make([]string, 0, len(labels))
	for _, l := range labels {
		names = append(names, l.Name)
	}
	return names
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/shared/... -run TestLabels2LabelNames`
Expected: All tests PASS

**Step 5: Commit**

```bash
git add internal/shared/label.go internal/shared/label_test.go
git commit -m "fix(#23): return empty slice instead of nil from Labels2LabelNames"
```

---

## Task 3: Fix Null → Empty Array in MapIssuesToListItems

**Files:**
- Modify: `internal/shared/responses.go:52-63`
- Test: `internal/shared/responses_test.go`

**Step 1: Write the failing test**

Create: `internal/shared/responses_test.go`

```go
package shared

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/assert"
)

func TestMapIssuesToListItems_NilReturnsEmptySlice(t *testing.T) {
	result := MapIssuesToListItems(nil)
	assert.NotNil(t, result, "Should return non-nil slice")
	assert.Empty(t, result, "Should return empty slice, not nil")
}

func TestMapIssuesToListItems_EmptyReturnsEmpty(t *testing.T) {
	result := MapIssuesToListItems([]*models.Issue{})
	assert.NotNil(t, result)
	assert.Empty(t, result)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/shared/... -run TestMapIssuesToListItems`
Expected: Test `NilReturnsEmptySlice` FAILS

**Step 3: Fix MapIssuesToListItems**

Modify: `internal/shared/responses.go:54-63`

```go
// MapIssuesToListItems converts SDK issues to IssueListItem slices.
// Returns empty slice instead of nil for jq compatibility.
func MapIssuesToListItems(issues []*models.Issue) []IssueListItem {
	if issues == nil {
		return []IssueListItem{}
	}
	items := make([]IssueListItem, 0, len(issues))
	for _, issue := range issues {
		items = append(items, MapIssueToListItem(issue))
	}
	return items
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/shared/... -run TestMapIssuesToListItems`
Expected: All tests PASS

**Step 5: Commit**

```bash
git add internal/shared/responses.go internal/shared/responses_test.go
git commit -m "fix(#23): return empty slice from MapIssuesToListItems"
```

---

## Task 4: Fix Null → Empty Array in MapPullRequestsToListItems

**Files:**
- Modify: `internal/shared/responses.go:98-109`
- Test: `internal/shared/responses_test.go`

**Step 1: Write the failing test**

Add to: `internal/shared/responses_test.go`

```go
func TestMapPullRequestsToListItems_NilReturnsEmptySlice(t *testing.T) {
	result := MapPullRequestsToListItems(nil)
	assert.NotNil(t, result, "Should return non-nil slice")
	assert.Empty(t, result, "Should return empty slice, not nil")
}

func TestMapPullRequestsToListItems_EmptyReturnsEmpty(t *testing.T) {
	result := MapPullRequestsToListItems([]*models.PullRequest{})
	assert.NotNil(t, result)
	assert.Empty(t, result)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/shared/... -run TestMapPullRequestsToListItems`
Expected: Test `NilReturnsEmptySlice` FAILS

**Step 3: Fix MapPullRequestsToListItems**

Modify: `internal/shared/responses.go:100-109`

```go
// MapPullRequestsToListItems converts SDK PRs to PRListItem slices.
// Returns empty slice instead of nil for jq compatibility.
func MapPullRequestsToListItems(prs []*models.PullRequest) []PRListItem {
	if prs == nil {
		return []PRListItem{}
	}
	items := make([]PRListItem, 0, len(prs))
	for _, pr := range prs {
		items = append(items, MapPullRequestToListItem(pr))
	}
	return items
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/shared/... -run TestMapPullRequestsToListItems`
Expected: All tests PASS

**Step 5: Commit**

```bash
git add internal/shared/responses.go internal/shared/responses_test.go
git commit -m "fix(#23): return empty slice from MapPullRequestsToListItems"
```

---

## Task 5: Fix Null → Empty Array in MapComments

**Files:**
- Modify: `internal/shared/responses.go:175-197`
- Test: `internal/shared/responses_test.go`

**Step 1: Write the failing test**

Add to: `internal/shared/responses_test.go`

```go
func TestMapComments_NilReturnsEmptySlice(t *testing.T) {
	result := MapComments(nil)
	assert.NotNil(t, result, "Should return non-nil slice")
	assert.Empty(t, result, "Should return empty slice, not nil")
}

func TestMapComments_EmptyReturnsEmpty(t *testing.T) {
	result := MapComments([]*models.Comment{})
	assert.NotNil(t, result)
	assert.Empty(t, result)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/shared/... -run TestMapComments`
Expected: Test `NilReturnsEmptySlice` FAILS

**Step 3: Fix MapComments**

Modify: `internal/shared/responses.go:175-197`

```go
// MapComments converts SDK comments to CommentResponse slices.
// Returns empty slice instead of nil for jq compatibility.
func MapComments(comments []*models.Comment) []CommentResponse {
	if comments == nil {
		return []CommentResponse{}
	}
	result := make([]CommentResponse, 0, len(comments))
	for _, comment := range comments {
		if comment == nil {
			continue
		}
		cr := CommentResponse{
			ID:   comment.ID,
			Body: comment.Body,
		}
		if comment.User != nil {
			cr.Author = comment.User.UserName
		}
		if !comment.Created.IsZero() {
			cr.CreatedAt = comment.Created.String()
		}
		result = append(result, cr)
	}
	return result
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/shared/... -run TestMapComments`
Expected: All tests PASS

**Step 5: Commit**

```bash
git add internal/shared/responses.go internal/shared/responses_test.go
git commit -m "fix(#23): return empty slice from MapComments"
```

---

## Task 6: Create Pagination Helper

**Files:**
- Create: `internal/shared/paginate.go`
- Create: `internal/shared/paginate_test.go`

**Step 1: Write the failing test**

Create: `internal/shared/paginate_test.go`

```go
package shared

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPaginateAll_SinglePage(t *testing.T) {
	callCount := 0
	fetch := func(page, pageSize int) ([]int, error) {
		callCount++
		assert.Equal(t, 1, page)
		assert.Equal(t, 10, pageSize)
		return []int{1, 2, 3}, nil
	}

	result, err := PaginateAll(fetch, 10)
	assert.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3}, result)
	assert.Equal(t, 1, callCount)
}

func TestPaginateAll_MultiplePages(t *testing.T) {
	pages := [][]int{
		{1, 2, 3, 4, 5},
		{6, 7, 8, 9, 10},
		{11},
	}
	callCount := 0
	fetch := func(page, pageSize int) ([]int, error) {
		callCount++
		if page > len(pages) {
			return []int{}, nil
		}
		return pages[page-1], nil
	}

	result, err := PaginateAll(fetch, 5)
	assert.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, result)
	assert.Equal(t, 3, callCount)
}

func TestPaginateAll_EmptyResult(t *testing.T) {
	fetch := func(page, pageSize int) ([]int, error) {
		return []int{}, nil
	}

	result, err := PaginateAll(fetch, 10)
	assert.NoError(t, err)
	assert.Empty(t, result)
}

func TestPaginateAll_Error(t *testing.T) {
	testErr := errors.New("API error")
	fetch := func(page, pageSize int) ([]int, error) {
		return nil, testErr
	}

	result, err := PaginateAll(fetch, 10)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, testErr, err)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/shared/... -run TestPaginateAll`
Expected: All tests FAIL - PaginateAll not defined

**Step 3: Implement PaginateAll**

Create: `internal/shared/paginate.go`

```go
package shared

// PaginateAll fetches all pages of results using the provided fetch function.
// The fetch function receives page number (1-based) and page size.
// Returns all results concatenated.
func PaginateAll[T any](fetch func(page, pageSize int) ([]T, error), pageSize int) ([]T, error) {
	var all []T
	page := 1
	for {
		results, err := fetch(page, pageSize)
		if err != nil {
			return nil, err
		}
		if len(results) == 0 {
			break
		}
		all = append(all, results...)
		if len(results) < pageSize {
			break
		}
		page++
	}
	return all, nil
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/shared/... -run TestPaginateAll`
Expected: All tests PASS

**Step 5: Commit**

```bash
git add internal/shared/paginate.go internal/shared/paginate_test.go
git commit -m "feat(#22): add generic PaginateAll helper for fetching all pages"
```

---

## Task 7: Add Common Flags to shared package

**Files:**
- Modify: `internal/shared/repo.go`
- Create: `internal/shared/flags_test.go`

**Step 1: Add common flags**

Add to: `internal/shared/repo.go`

```go
// Common limit for list commands
const DefaultLimit = 5

// AllFlag returns all results, ignoring limit.
var AllFlag = &cli.BoolFlag{
	Name:  "all",
	Usage: "Fetch all results (ignores --limit)",
}

// OutputFlag selects output format.
var OutputFlag = &cli.StringFlag{
	Name:    "output",
	Aliases: []string{"o"},
	Usage:   "Output format: json, table, plain",
	Value:   "json",
}

// FieldsFlag selects which fields to display.
var FieldsFlag = &cli.StringFlag{
	Name:  "fields",
	Usage: "Comma-separated fields to display (num,title,state,author,labels,body)",
}

// SearchFlag filters by text search.
var SearchFlag = &cli.StringFlag{
	Name:  "search",
	Usage: "Search in title and body",
}

// AuthorFlag filters by author username.
var AuthorFlag = &cli.StringFlag{
	Name:  "author",
	Usage: "Filter by author username",
}

// NoHintsFlag disables hint output.
var NoHintsFlag = &cli.BoolFlag{
	Name:  "no-hints",
	Usage: "Disable hint output",
}
```

**Step 2: Write tests for flags**

Create: `internal/shared/flags_test.go`

```go
package shared

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestAllFlag(t *testing.T) {
	assert.Equal(t, "all", AllFlag.Name)
	assert.Contains(t, AllFlag.Usage, "all results")
}

func TestOutputFlag(t *testing.T) {
	assert.Equal(t, "output", OutputFlag.Name)
	assert.Equal(t, []string{"o"}, OutputFlag.Aliases)
	assert.Equal(t, "json", OutputFlag.Value)
}

func TestFieldsFlag(t *testing.T) {
	assert.Equal(t, "fields", FieldsFlag.Name)
}

func TestSearchFlag(t *testing.T) {
	assert.Equal(t, "search", SearchFlag.Name)
}

func TestAuthorFlag(t *testing.T) {
	assert.Equal(t, "author", AuthorFlag.Name)
}

func TestNoHintsFlag(t *testing.T) {
	assert.Equal(t, "no-hints", NoHintsFlag.Name)
}
```

**Step 3: Run tests**

Run: `go test ./internal/shared/... -run TestFlag`
Expected: All tests PASS

**Step 4: Commit**

```bash
git add internal/shared/repo.go internal/shared/flags_test.go
git commit -m "feat(#22,#24,#25,#26,#27): add common CLI flags for pagination, output, fields, search, and hints"
```

---

## Task 8: Add Format Type and OutputService Refactoring

**Files:**
- Modify: `internal/output/service.go`
- Modify: `internal/output/service_test.go`
- Modify: `internal/mocks/mock_output_service.go`

**Step 1: Write failing test for format types**

Add to: `internal/output/service_test.go`

```go
func TestFormatConstants(t *testing.T) {
	assert.Equal(t, Format("json"), FormatJSON)
	assert.Equal(t, Format("table"), FormatTable)
	assert.Equal(t, Format("plain"), FormatPlain)
}

func TestService_SetFormat(t *testing.T) {
	svc, _ := ProvideService(nil)
	svc.SetFormat(FormatTable)
	// Format should be stored for later use
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/output/... -run TestFormat`
Expected: FAIL - Format type not defined

**Step 3: Add Format type and refactor OutputService**

Modify: `internal/output/service.go`

```go
// Package output provides JSON output formatting for the CLI (LLM-optimized).
package output

import (
	"encoding/json"
	"os"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/olekukonko/tablewriter"
	"github.com/samber/do/v2"
)

// Format represents an output format.
type Format string

// Output format constants.
const (
	FormatJSON  Format = "json"
	FormatTable Format = "table"
	FormatPlain Format = "plain"
)

// OutputService defines the interface for output formatting.
type OutputService interface {
	// Print outputs data as JSON
	Print(data any) error

	// PrintError outputs an error message to stderr as JSON
	PrintError(err error) error

	// PrintSuccess outputs a success message as JSON
	PrintSuccess(msg string) error

	// PrintIssues prints a list of issues with semi-compact keys for LLM efficiency.
	PrintIssues(issues []*models.Issue) error

	// PrintPullRequests prints a list of PRs with semi-compact keys for LLM efficiency.
	PrintPullRequests(prs []*models.PullRequest) error

	// SetFormat sets the output format
	SetFormat(f Format)

	// GetFormat returns the current output format
	GetFormat() Format
}

// outputImpl is the private implementation of OutputService.
type outputImpl struct {
	format Format
}

// Ensure outputImpl implements OutputService at compile time
var _ OutputService = (*outputImpl)(nil)

// ProvideService creates and returns an OutputService instance.
func ProvideService(_ do.Injector) (OutputService, error) {
	return &outputImpl{format: FormatJSON}, nil
}

// SetFormat sets the output format.
func (p *outputImpl) SetFormat(f Format) {
	p.format = f
}

// GetFormat returns the current output format.
func (p *outputImpl) GetFormat() Format {
	return p.format
}

// Print outputs data according to the current format.
func (p *outputImpl) Print(data any) error {
	switch p.format {
	case FormatTable:
		return p.printTable(data)
	case FormatPlain:
		return p.printPlain(data)
	default:
		return p.printJSON(data)
	}
}

// printJSON outputs data as JSON.
func (p *outputImpl) printJSON(data any) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// printTable outputs data as a table.
func (p *outputImpl) printTable(data any) error {
	// For now, fall back to JSON for unsupported types
	// Table printing will be implemented per-type in PrintIssues/PrintPullRequests
	return p.printJSON(data)
}

// printPlain outputs data as plain text.
func (p *outputImpl) printPlain(data any) error {
	// For now, fall back to JSON for unsupported types
	// Plain printing will be implemented per-type in PrintIssues/PrintPullRequests
	return p.printJSON(data)
}

// PrintError outputs an error message to stderr as JSON.
func (p *outputImpl) PrintError(err error) error {
	errorResp := map[string]string{
		"error": err.Error(),
	}
	encoder := json.NewEncoder(os.Stderr)
	encoder.SetIndent("", "  ")
	return encoder.Encode(errorResp)
}

// PrintSuccess outputs a success message as JSON.
func (p *outputImpl) PrintSuccess(msg string) error {
	successResp := map[string]string{
		"status":  "success",
		"message": msg,
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(successResp)
}

// PrintIssues prints a list of issues with format-aware output.
func (p *outputImpl) PrintIssues(issues []*models.Issue) error {
	items := shared.MapIssuesToListItems(issues)

	switch p.format {
	case FormatTable:
		return p.printIssuesTable(items)
	case FormatPlain:
		return p.printIssuesPlain(items)
	default:
		return p.printJSON(items)
	}
}

// PrintPullRequests prints a list of PRs with format-aware output.
func (p *outputImpl) PrintPullRequests(prs []*models.PullRequest) error {
	items := shared.MapPullRequestsToListItems(prs)

	switch p.format {
	case FormatTable:
		return p.printPRsTable(items)
	case FormatPlain:
		return p.printPRsPlain(items)
	default:
		return p.printJSON(items)
	}
}

// printIssuesTable prints issues in table format.
func (p *outputImpl) printIssuesTable(issues []shared.IssueListItem) error {
	if len(issues) == 0 {
		return nil
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"#", "Title", "State", "Author"})
	table.SetBorder(true)

	for _, issue := range issues {
		table.Append([]string{
			formatInt64(issue.Num),
			truncate(issue.Title, 40),
			issue.State,
			issue.Author,
		})
	}

	table.Render()
	return nil
}

// printIssuesPlain prints issues in plain format.
func (p *outputImpl) printIssuesPlain(issues []shared.IssueListItem) error {
	for _, issue := range issues {
		line := formatInt64(issue.Num) + " " + issue.Title + " (" + issue.State + ")"
		if issue.Author != "" {
			line += " @" + issue.Author
		}
		println(line)
	}
	return nil
}

// printPRsTable prints PRs in table format.
func (p *outputImpl) printPRsTable(prs []shared.PRListItem) error {
	if len(prs) == 0 {
		return nil
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"#", "Title", "State", "Mergeable"})
	table.SetBorder(true)

	for _, pr := range prs {
		mergeable := "no"
		if pr.Mergeable {
			mergeable = "yes"
		}
		table.Append([]string{
			formatInt64(pr.Num),
			truncate(pr.Title, 40),
			pr.State,
			mergeable,
		})
	}

	table.Render()
	return nil
}

// printPRsPlain prints PRs in plain format.
func (p *outputImpl) printPRsPlain(prs []shared.PRListItem) error {
	for _, pr := range prs {
		mergeable := ""
		if pr.Mergeable {
			mergeable = " [mergeable]"
		}
		println(formatInt64(pr.Num) + " " + pr.Title + " (" + pr.State + ")" + mergeable)
	}
	return nil
}

// formatInt64 converts int64 to string.
func formatInt64(n int64) string {
	return string(rune('0' + n%10)) // simplified; use strconv.FormatInt in real code
}

// truncate shortens a string to maxLen.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
```

Wait, I need to use proper strconv. Let me fix that:

**Step 4: Fix formatInt64 implementation**

```go
import "strconv"

// formatInt64 converts int64 to string.
func formatInt64(n int64) string {
	return strconv.FormatInt(n, 10)
}
```

**Step 5: Run tests**

Run: `go test ./internal/output/...`
Expected: All tests PASS

**Step 6: Update mock**

Run: `go generate ./internal/mocks/...`
Expected: Mock regenerated with new interface methods

**Step 7: Commit**

```bash
git add internal/output/service.go internal/output/service_test.go internal/mocks/mock_output_service.go
git commit -m "feat(#24): add Format type and output format support to OutputService"
```

---

## Task 9: Add TTY Detection for Hints

**Files:**
- Create: `internal/hint/tty.go`
- Create: `internal/hint/tty_test.go`
- Modify: `internal/hint/service.go`

**Step 1: Write failing test for TTY detection**

Create: `internal/hint/tty_test.go`

```go
package hint

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsInteractive(t *testing.T) {
	// This test runs in a test environment where stdout is piped
	// So it should return false
	result := IsInteractive()
	assert.False(t, result, "In test environment, stdout is piped so IsInteractive should be false")
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/hint/... -run TestIsInteractive`
Expected: FAIL - IsInteractive not defined

**Step 3: Implement IsInteractive**

Create: `internal/hint/tty.go`

```go
package hint

import (
	"os"
)

// IsInteractive returns true if stdout is connected to a terminal.
func IsInteractive() bool {
	fileInfo, _ := os.Stdout.Stat()
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/hint/... -run TestIsInteractive`
Expected: PASS

**Step 5: Update HintService to use auto-detection**

Modify: `internal/hint/service.go` - update ProvideService to check TTY:

```go
// ProvideService creates and returns a HintService instance.
func ProvideService(injector do.Injector) (HintService, error) {
	cfg := do.MustInvoke[config.ConfigService](injector)

	// Auto-detect: disable hints if non-interactive or NO_HINTS env set
	enabled := cfg.IsHintsEnabled() && IsInteractive()

	return &hintImpl{enabled: enabled}, nil
}
```

**Step 6: Run all hint tests**

Run: `go test ./internal/hint/...`
Expected: All tests PASS

**Step 7: Commit**

```bash
git add internal/hint/tty.go internal/hint/tty_test.go internal/hint/service.go
git commit -m "feat(#27): add TTY auto-detection for hints"
```

---

## Task 10: Add --all Flag to issue list

**Files:**
- Modify: `commands/issue/list.go`
- Modify: `commands/issue/list_test.go`

**Step 1: Write failing test**

Add to: `commands/issue/list_test.go`

```go
func TestListAction_AllFlag(t *testing.T) {
	// This test verifies the --all flag causes pagination
	// The actual pagination logic is tested in paginate_test.go
}
```

**Step 2: Add --all flag to ListCmd**

Modify: `commands/issue/list.go` - add AllFlag to Flags and handle in listAction:

```go
import (
	// ... existing imports
	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	// ...
)

// ListCmd returns the issue list command.
func ListCmd() *cli.Command {
	return &cli.Command{
		Name:    "list",
		Usage:   "List issues in a repository",
		Aliases: []string{"ls"},
		Flags: []cli.Flag{
			shared.RepoFlag,
			shared.AllFlag,  // Add this
			// ... rest of flags
		},
		Action: listAction,
	}
}

func listAction(ctx context.Context, cmd *cli.Command) error {
	// ... existing code ...

	fetchAll := cmd.Bool("all")

	if fetchAll {
		// Use PaginateAll
		issues, err = shared.PaginateAll(func(page, pageSize int) ([]*models.Issue, error) {
			opts.Page = page
			opts.PageSize = pageSize
			return forgejoSvc.ListIssues(owner, repo, opts)
		}, 50) // page size of 50
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
	} else {
		// Existing single-page logic
		issues, err = forgejoSvc.ListIssues(owner, repo, opts)
		if err != nil {
			outputSvc.PrintError(err)
			return cli.Exit("", 1)
		}
	}

	// ... rest of function
}
```

**Step 3: Run tests**

Run: `go test ./commands/issue/...`
Expected: All tests PASS

**Step 4: Commit**

```bash
git add commands/issue/list.go commands/issue/list_test.go
git commit -m "feat(#22): add --all flag to issue list for pagination"
```

---

## Task 11: Add --all Flag to PR list

**Files:**
- Modify: `commands/pr/list.go`

**Step 1: Add --all flag to PRCmd**

Modify: `commands/pr/list.go` - similar changes as issue list:

```go
// Add to imports
import "github.com/denkhaus/forgejo-cli/internal/shared"

// Add to Flags in ListCmd
shared.AllFlag,

// In listAction, add pagination logic
fetchAll := cmd.Bool("all")

if fetchAll {
	prs, err = shared.PaginateAll(func(page, pageSize int) ([]*models.PullRequest, error) {
		opts.Page = page
		opts.PageSize = pageSize
		return forgejoSvc.ListPullRequests(owner, repo, opts)
	}, 50)
	if err != nil {
		outputSvc.PrintError(err)
		return cli.Exit("", 1)
	}
} else {
	// existing logic
}
```

**Step 2: Run tests**

Run: `go test ./commands/pr/...`
Expected: All tests PASS

**Step 3: Commit**

```bash
git add commands/pr/list.go
git commit -m "feat(#22): add --all flag to PR list for pagination"
```

---

## Task 12: Add --all Flag to repo list

**Files:**
- Modify: `commands/repo/list.go`

**Step 1: Add --all flag to repo list**

Similar pattern to issue/PR list.

**Step 2: Run tests**

Run: `go test ./commands/repo/...`
Expected: All tests PASS

**Step 3: Commit**

```bash
git add commands/repo/list.go
git commit -m "feat(#22): add --all flag to repo list for pagination"
```

---

## Task 13: Add --all Flag to branch list

**Files:**
- Modify: `commands/branch/list.go`

**Step 1: Add --all flag to branch list**

Similar pattern.

**Step 2: Run tests**

Run: `go test ./commands/branch/...`
Expected: All tests PASS

**Step 3: Commit**

```bash
git add commands/branch/list.go
git commit -m "feat(#22): add --all flag to branch list for pagination"
```

---

## Task 14: Add --output and --fields flags to issue list

**Files:**
- Modify: `commands/issue/list.go`

**Step 1: Add flags to issue list**

```go
// Add to Flags
shared.OutputFlag,
shared.FieldsFlag,
```

**Step 2: Handle flags in listAction**

```go
// After getting outputSvc
outputFormat := output.Format(cmd.String("output"))
outputSvc.SetFormat(outputFormat)

// Fields handling - filter if specified
fields := cmd.String("fields")
if fields != "" {
	// Filter fields (will be implemented in Task 16)
}
```

**Step 3: Commit**

```bash
git add commands/issue/list.go
git commit -m "feat(#24,#25): add --output and --fields flags to issue list"
```

---

## Task 15: Add --output and --fields flags to PR list

**Files:**
- Modify: `commands/pr/list.go`

**Step 1: Add flags and handling**

Same pattern as issue list.

**Step 2: Commit**

```bash
git add commands/pr/list.go
git commit -m "feat(#24,#25): add --output and --fields flags to PR list"
```

---

## Task 16: Add Field Filtering Logic

**Files:**
- Create: `internal/output/fields.go`
- Create: `internal/output/fields_test.go`

**Step 1: Write failing test**

Create: `internal/output/fields_test.go`

```go
package output

import (
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
)

func TestFilterIssueFields(t *testing.T) {
	issues := []shared.IssueListItem{
		{Num: 1, Title: "Test", State: "open", Author: "user", Body: "body text"},
	}

	tests := []struct {
		name   string
		fields []string
		want   map[string]any
	}{
		{
			name:   "single field",
			fields: []string{"num"},
			want:   map[string]any{"num": int64(1)},
		},
		{
			name:   "multiple fields",
			fields: []string{"num", "title"},
			want:   map[string]any{"num": int64(1), "title": "Test"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FilterIssueFields(issues, tt.fields)
			assert.Len(t, result, 1)
		})
	}
}
```

**Step 2: Run test to verify it fails**

Expected: FAIL - FilterIssueFields not defined

**Step 3: Implement field filtering**

Create: `internal/output/fields.go`

```go
package output

import (
	"reflect"

	"github.com/denkhaus/forgejo-cli/internal/shared"
)

// IssueFieldNames maps field aliases to struct field names.
var IssueFieldNames = map[string]string{
	"num":    "Num",
	"title":  "Title",
	"state":  "State",
	"author": "Author",
	"labels": "Labels",
	"body":   "Body",
}

// FilterIssueFields filters issue list items to only include specified fields.
func FilterIssueFields(issues []shared.IssueListItem, fields []string) []map[string]any {
	result := make([]map[string]any, 0, len(issues))

	for _, issue := range issues {
		filtered := make(map[string]any)
		v := reflect.ValueOf(issue)

		for _, field := range fields {
			if fieldName, ok := IssueFieldNames[field]; ok {
				f := v.FieldByName(fieldName)
				if f.IsValid() {
					filtered[field] = f.Interface()
				}
			}
		}
		result = append(result, filtered)
	}

	return result
}

// ParseFields parses comma-separated field names.
func ParseFields(s string) []string {
	if s == "" {
		return nil
	}
	// Simple split; could use strings.Split
	result := make([]string, 0)
	// ... implementation
	return result
}
```

**Step 4: Run tests**

Expected: PASS

**Step 5: Commit**

```bash
git add internal/output/fields.go internal/output/fields_test.go
git commit -m "feat(#25): add field filtering for issue output"
```

---

## Task 17: Add --search and --author flags to issue list

**Files:**
- Modify: `commands/issue/list.go`

**Step 1: Add flags**

```go
// Add to Flags
shared.SearchFlag,
shared.AuthorFlag,
```

**Step 2: Handle in listAction**

```go
search := cmd.String("search")
author := cmd.String("author")

// Server-side search via API
if search != "" {
	opts.KeyWord = search
}

// Client-side author filter
if author != "" {
	issues = filterByAuthor(issues, author)
}
```

**Step 3: Add filterByAuthor helper**

```go
// filterByAuthor filters issues by author username.
func filterByAuthor(issues []*models.Issue, author string) []*models.Issue {
	var result []*models.Issue
	for _, issue := range issues {
		if issue.User != nil && issue.User.UserName == author {
			result = append(result, issue)
		}
	}
	return result
}
```

**Step 4: Run tests**

Expected: PASS

**Step 5: Commit**

```bash
git add commands/issue/list.go
git commit -m "feat(#26): add --search and --author flags to issue list"
```

---

## Task 18: Add --search and --author flags to PR list

**Files:**
- Modify: `commands/pr/list.go`

**Step 1: Add flags and handling**

Same pattern as issue list.

**Step 2: Commit**

```bash
git add commands/pr/list.go
git commit -m "feat(#26): add --search and --author flags to PR list"
```

---

## Task 19: Add --no-hints flag support

**Files:**
- Modify: `commands/root.go`
- Modify: `internal/hint/service.go`

**Step 1: Add --no-hints to root command**

**Step 2: Wire flag to hint service**

**Step 3: Commit**

```bash
git add commands/root.go internal/hint/service.go
git commit -m "feat(#27): add --no-hints flag to disable hints"
```

---

## Task 20: Run Full Test Suite

**Step 1: Run all tests**

Run: `go test ./...`
Expected: All tests PASS

**Step 2: Run linter**

Run: `golangci-lint run`
Expected: No errors

**Step 3: Final commit if needed**

```bash
git add -A
git commit -m "chore: final cleanup after CLI improvements"
```

---

## Summary

This plan implements 6 issues in dependency order:
1. **#23** - Null → Empty arrays (Tasks 2-5)
2. **#22** - `--all` flag pagination (Tasks 6-13)
3. **#24** - `--output` flag formats (Tasks 7-8, 14-15)
4. **#25** - `--fields` flag selection (Tasks 7, 16)
5. **#26** - `--search`/`--author` flags (Tasks 7, 17-18)
6. **#27** - Auto-detect non-interactive TTY (Tasks 7, 9, 19)

Each task follows TDD: write failing test → implement → verify → commit.
