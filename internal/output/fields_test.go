package output

import (
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
)

func TestFilterIssueFields(t *testing.T) {
	issues := []shared.IssueListItem{
		{Num: 1, Title: "Test Issue", State: "open", Author: "user1", Body: "body text"},
	}

	tests := []struct {
		name   string
		fields []string
		check  func(t *testing.T, result []map[string]any)
	}{
		{
			name:   "single field",
			fields: []string{"num"},
			check: func(t *testing.T, result []map[string]any) {
				assert.Len(t, result, 1)
				assert.Equal(t, int64(1), result[0]["num"])
				assert.Len(t, result[0], 1)
			},
		},
		{
			name:   "multiple fields",
			fields: []string{"num", "title", "state"},
			check: func(t *testing.T, result []map[string]any) {
				assert.Len(t, result, 1)
				assert.Equal(t, int64(1), result[0]["num"])
				assert.Equal(t, "Test Issue", result[0]["title"])
				assert.Equal(t, "open", result[0]["state"])
				assert.Len(t, result[0], 3)
			},
		},
		{
			name:   "all fields",
			fields: []string{"num", "title", "state", "author", "labels", "body"},
			check: func(t *testing.T, result []map[string]any) {
				assert.Len(t, result, 1)
				assert.Len(t, result[0], 6)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FilterIssueFields(issues, tt.fields)
			tt.check(t, result)
		})
	}
}

func TestParseFields(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"num,title", []string{"num", "title"}},
		{"  num , title  ", []string{"num", "title"}},
		{"", nil},
		{"num", []string{"num"}},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := ParseFields(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFilterPRFields(t *testing.T) {
	prs := []shared.PRListItem{
		{Num: 1, Title: "Fix bug", State: "open", Mergeable: true, Assignee: "user1", Labels: []string{"bug"}},
		{Num: 2, Title: "Add feature", State: "closed", Mergeable: false, Milestone: "v1.0"},
	}

	tests := []struct {
		name   string
		fields []string
		check  func(t *testing.T, result []map[string]any)
	}{
		{
			name:   "single field",
			fields: []string{"num"},
			check: func(t *testing.T, result []map[string]any) {
				assert.Len(t, result, 2)
				assert.Equal(t, int64(1), result[0]["num"])
				assert.Equal(t, int64(2), result[1]["num"])
				assert.Len(t, result[0], 1)
			},
		},
		{
			name:   "multiple fields",
			fields: []string{"num", "title", "state"},
			check: func(t *testing.T, result []map[string]any) {
				assert.Len(t, result, 2)
				assert.Equal(t, int64(1), result[0]["num"])
				assert.Equal(t, "Fix bug", result[0]["title"])
				assert.Equal(t, "open", result[0]["state"])
				assert.Len(t, result[0], 3)
			},
		},
		{
			name:   "all main fields",
			fields: []string{"num", "title", "state", "mergeable", "labels"},
			check: func(t *testing.T, result []map[string]any) {
				assert.Len(t, result, 2)
				assert.Len(t, result[0], 5)
				assert.Equal(t, true, result[0]["mergeable"])
				assert.Len(t, result[0]["labels"].([]string), 1)
			},
		},
		{
			name:   "mergeable field",
			fields: []string{"num", "mergeable"},
			check: func(t *testing.T, result []map[string]any) {
				assert.Len(t, result, 2)
				assert.Equal(t, true, result[0]["mergeable"])
				assert.Equal(t, false, result[1]["mergeable"])
			},
		},
		{
			name:   "assignee field",
			fields: []string{"num", "assignee"},
			check: func(t *testing.T, result []map[string]any) {
				assert.Len(t, result, 2)
				assert.Equal(t, "user1", result[0]["assignee"])
				// Second PR has no assignee, but field exists (nil/empty)
				_, exists := result[1]["assignee"]
				assert.True(t, exists)
			},
		},
		{
			name:   "milestone field",
			fields: []string{"num", "milestone"},
			check: func(t *testing.T, result []map[string]any) {
				assert.Len(t, result, 2)
				assert.Equal(t, "v1.0", result[1]["milestone"])
			},
		},
		{
			name:   "labels field",
			fields: []string{"num", "labels"},
			check: func(t *testing.T, result []map[string]any) {
				assert.Len(t, result, 2)
				labels := result[0]["labels"].([]string)
				assert.Len(t, labels, 1)
				assert.Equal(t, "bug", labels[0])
			},
		},
		{
			name:   "empty fields list",
			fields: []string{},
			check: func(t *testing.T, result []map[string]any) {
				assert.Len(t, result, 2)
				assert.Empty(t, result[0])
			},
		},
		{
			name:   "unknown fields ignored",
			fields: []string{"num", "unknown_field", "title"},
			check: func(t *testing.T, result []map[string]any) {
				assert.Len(t, result, 2)
				assert.Len(t, result[0], 2) // only num and title
				assert.Equal(t, int64(1), result[0]["num"])
				assert.Equal(t, "Fix bug", result[0]["title"])
				assert.NotContains(t, result[0], "unknown_field")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FilterPRFields(prs, tt.fields)
			tt.check(t, result)
		})
	}
}

func TestFilterPRFields_EmptySlice(t *testing.T) {
	result := FilterPRFields([]shared.PRListItem{}, []string{"num"})
	assert.Empty(t, result)
}
