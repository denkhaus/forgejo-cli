# Forgejo CLI Improvements Design

**Date:** 2026-03-08
**Issues:** #22, #23, #24, #25, #26, #27

## Overview

This design addresses 6 open issues to improve forgejo-cli for both human and programmatic usage. Features are implemented in dependency order, each building on the previous.

## Implementation Order

1. **#23** - Return empty arrays instead of null
2. **#22** - Add `--all` flag for pagination
3. **#24** - Add `--output` flag for formats
4. **#25** - Add `--fields` flag for column selection
5. **#26** - Add native search/filter flags
6. **#27** - Auto-detect non-interactive TTY for hints

---

## 1. Foundation - Null → Empty Array (#23)

**Problem:** When an issue/PR has no labels, `labels` returns `null` instead of `[]`, breaking jq filters.

**Solution:** Normalize at response builder level in `internal/shared/responses.go`.

**Affected fields:**
- `labels` on issues, PRs
- `assignees` on issues, PRs
- `comments` on issue/PR view responses

**Implementation:**

```go
// In response builder functions
if issue.Labels == nil {
    issue.Labels = []*models.Label{}
}
```

**Rationale:** More explicit than reflection-based normalization, easier to test.

---

## 2. Pagination - `--all` Flag (#22)

**Problem:** Default `--limit` is 5. Users must guess high values to get all results.

**Solution:** Add `--all` flag that fetches all pages automatically.

**Flag:**
```go
&cli.BoolFlag{
    Name:  "all",
    Usage: "Fetch all results (ignores --limit)",
}
```

**Pagination helper:**
```go
// internal/shared/paginate.go
func PaginateAll[T any](
    fetch func(page, pageSize int) ([]T, error),
    pageSize int,
) ([]T, error) {
    var all []T
    page := 1
    for {
        results, err := fetch(page, pageSize)
        if err != nil { return nil, err }
        if len(results) == 0 { break }
        all = append(all, results...)
        if len(results) < pageSize { break }
        page++
    }
    return all, nil
}
```

**Apply to:** `issue list`, `pr list`, `repo list`, `branch list`

---

## 3. Output Formats - `--output` Flag (#24)

**Problem:** CLI outputs only JSON. Humans need readable tables.

**Solution:** Add `--output` flag with `json` (default), `table`, and `plain` formats.

**Global flag:**
```go
var OutputFlag = &cli.StringFlag{
    Name:    "output",
    Aliases: []string{"o"},
    Usage:   "Output format: json, table, plain",
    Value:   "json",
}
```

**OutputService refactoring:**
```go
type Format string

const (
    FormatJSON  Format = "json"
    FormatTable Format = "table"
    FormatPlain Format = "plain"
)

func (s *Service) SetFormat(f Format) {
    s.format = f
}

func (s *Service) PrintIssues(issues []*models.Issue) error {
    switch s.format {
    case FormatTable:
        return s.printIssuesTable(issues)
    case FormatPlain:
        return s.printIssuesPlain(issues)
    default:
        return s.printJSON(issues)
    }
}
```

**Table format:**
```
| #   | Title           | State | Author    |
|-----|-----------------|-------|-----------|
| 121 | Fix bug         | open  | denkhaus  |
| 120 | Add feature     | closed| user2     |
```

**Plain format:**
```
#121 Fix bug (open) @denkhaus
#120 Add feature (closed) @user2
```

**Dependency:** `github.com/olekukonko/tablewriter` for table rendering.

---

## 4. Field Selection - `--fields` Flag (#25)

**Problem:** Full JSON objects waste tokens. Users only need specific fields.

**Solution:** Add `--fields` flag to select which fields to include.

**Flag:**
```go
var FieldsFlag = &cli.StringFlag{
    Name:  "fields",
    Usage: "Comma-separated fields (num,title,state,author,labels)",
}
```

**Usage:**
```bash
forgejo issue list --fields num,title,state
forgejo issue list --fields num,title --output table
```

**Field filtering:**
```go
// internal/output/fields.go
var issueFields = map[string]string{
    "num":    "num",
    "title":  "title",
    "state":  "state",
    "author": "author",
    "labels": "labels",
    "body":   "body",
}

func FilterFields(data any, fields []string) any {
    // Reflection-based field extraction
}
```

**Default fields per format:**
- JSON: all fields
- Table: `num,title,state,author`
- Plain: `num,title,state`

---

## 5. Search Flags - Native Filtering (#26)

**Problem:** All filtering requires jq piping.

**Solution:** Add `--search` and `--author` flags.

**Flags:**
```go
&cli.StringFlag{
    Name:  "search",
    Usage: "Search in title and body",
},
&cli.StringFlag{
    Name:  "author",
    Usage: "Filter by author username",
},
```

**Server-side vs client-side:**

| Filter | Implementation |
|--------|---------------|
| `--search` | Server-side via `ListIssueOption.KeyWord` |
| `--author` | Client-side (API doesn't support) |

**Client-side author filter:**
```go
func filterByAuthor(issues []*models.Issue, author string) []*models.Issue {
    var result []*models.Issue
    for _, issue := range issues {
        if issue.Author != nil && issue.Author.UserName == author {
            result = append(result, issue)
        }
    }
    return result
}
```

**Apply to:** `issue list`, `pr list`

---

## 6. Hints Auto-Detection (#27)

**Problem:** Hints add noise for agents/automation.

**Solution:** Detect non-interactive TTY and disable hints automatically.

**Detection:**
```go
func IsInteractive() bool {
    fileInfo, _ := os.Stdout.Stat()
    return (fileInfo.Mode() & os.ModeCharDevice) != 0
}
```

**Behavior matrix:**

| Environment | Hints |
|-------------|-------|
| Interactive terminal | Enabled |
| Piped/redirected | Disabled |
| `--output json` | Disabled |
| `--no-hints` flag | Disabled |

**No `--quiet` flag needed:** Auto-detection + `--no-hints` covers all cases.

---

## Dependencies

Add to `go.mod`:
```
github.com/olekukonko/tablewriter v0.0.5
```

## Testing Strategy

Each PR should include:
1. Unit tests for new functions (pagination helper, field filtering)
2. Integration tests for flag behavior
3. Manual testing of output formats

## Rollout

1. Merge PRs sequentially in dependency order
2. Each PR should pass lint and tests
3. Consider a minor version bump after all features merged
