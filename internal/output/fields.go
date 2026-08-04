// Package output provides field filtering and output formatting utilities.
package output

import (
	"reflect"
	"strings"

	"github.com/denkhaus/forgejo-cli/internal/shared"
)

// JSON/API field keys and display headers shared across output mappers, list
// builders, and --fields selectors. Centralising them as constants (ADR 0002)
// removes the hardcoded-string duplication goconst flagged and retires the
// prior //nolint:goconst markers on the case selectors in this package.
const (
	// Field* values are lowercase JSON/API field keys.
	FieldAssignee     = "assignee"
	FieldAuthor       = "author"
	FieldAuto         = "auto"
	FieldBody         = "body"
	FieldCanMerge     = "can_merge"
	FieldCanPush      = "can_push"
	FieldClosedIssues = "closed_issues"
	FieldColor        = "color"
	FieldCommit       = "commit"
	FieldCreated      = "created"
	FieldCreatedAt    = "created_at"
	FieldDescription  = "description"
	FieldDraft        = "draft"
	FieldDuration     = "duration"
	FieldEvent        = "event"
	FieldFullName     = "full_name"
	FieldID           = "id"
	FieldLabels       = "labels"
	FieldMergeable    = "mergeable"
	FieldName         = "name"
	FieldNum          = "num"
	FieldOpenIssues   = "open_issues"
	FieldPrerelease   = "prerelease"
	FieldProtected    = "protected"
	FieldPrivate      = "private"
	FieldRef          = "ref"
	FieldRun          = "run"
	FieldRunID        = "run_id"
	FieldRunsOn       = "runs_on"
	FieldAttempt      = "attempt"
	FieldNeeds        = "needs"
	// Action artifact fields (plan 0001 W4).
	FieldSize        = "size_in_bytes"
	FieldExpired     = "expired"
	FieldExpiresAt   = "expires_at"
	FieldUpdatedAt   = "updated_at"
	FieldDownloadURL = "archive_download_url"
	FieldStarted     = "started"
	FieldState       = "state"
	FieldStatus      = "status"
	FieldSuccess     = "success"
	FieldStars       = "stars"
	FieldTarget      = "target"
	FieldTagName     = "tag_name"
	FieldTitle       = "title"
	FieldTrigger     = "trigger"
	FieldUpdated     = "updated"
	FieldURL         = "url"
	FieldVersion     = "version"
	FieldWhen        = "when"
	FieldWorkflow    = "workflow"

	// Header* values are capitalised display column headers. They double as
	// reflect struct-field names in the field-name maps below (the field key
	// "title" maps to the struct field "Title"); the strings are identical so
	// both uses share the constant.
	HeaderLabels = "Labels"
	HeaderState  = "State"
	HeaderTitle  = "Title"
)

// IssueFieldNames maps field aliases to struct field names.
var IssueFieldNames = map[string]string{
	FieldNum:    "Num",
	FieldTitle:  HeaderTitle,
	FieldState:  HeaderState,
	FieldAuthor: "Author",
	FieldLabels: HeaderLabels,
	FieldBody:   "Body",
}

// PRFieldNames maps PR field aliases to struct field names.
var PRFieldNames = map[string]string{
	FieldNum:       "Num",
	FieldTitle:     HeaderTitle,
	FieldState:     HeaderState,
	FieldMergeable: "Mergeable",
	FieldAssignee:  "Assignee",
	"milestone":    "Milestone",
	FieldLabels:    HeaderLabels,
	"created":      "Created",
	"updated":      "Updated",
	FieldBody:      "Body",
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

// FilterPRFields filters PR list items to only specified fields.
func FilterPRFields(prs []shared.PRListItem, fields []string) []map[string]any {
	result := make([]map[string]any, 0, len(prs))

	for _, pr := range prs {
		filtered := make(map[string]any)
		v := reflect.ValueOf(pr)

		for _, field := range fields {
			if fieldName, ok := PRFieldNames[field]; ok {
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
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}
