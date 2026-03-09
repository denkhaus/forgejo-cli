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
