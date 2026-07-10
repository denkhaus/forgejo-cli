// Package output provides field filtering and output formatting utilities.
package output

import (
	"reflect"
	"strings"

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

// PRFieldNames maps PR field aliases to struct field names.
var PRFieldNames = map[string]string{
	"num":       "Num",
	"title":     "Title",
	"state":     "State",
	"mergeable": "Mergeable",
	"assignee":  "Assignee",
	"milestone": "Milestone",
	"labels":    "Labels",
	"created":   "Created",
	"updated":   "Updated",
	"body":      "Body",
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

// FilterPRFields filters PR list items to only include specified fields.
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
