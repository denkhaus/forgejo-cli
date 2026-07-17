package output

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMinimalIssue(t *testing.T) {
	tests := []struct {
		name    string
		issue   *models.Issue
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name: "basic issue",
			issue: &models.Issue{
				Index: 123,
				Title: "Bug report",
				State: constants.StateOpen,
			},
			check: func(t *testing.T, out string) {
				var result map[string]any
				err := json.Unmarshal([]byte(out), &result)
				require.NoError(t, err)
				assert.Equal(t, float64(123), result["num"])
				assert.Equal(t, "Bug report", result["title"])
				assert.Equal(t, "open", result["state"])
			},
		},
		{
			name: "issue with labels",
			issue: &models.Issue{
				Index: 456,
				Title: "Feature request",
				State: constants.StateClosed,
				Labels: []*models.Label{
					{Name: "enhancement"},
					{Name: "good first issue"},
				},
			},
			check: func(t *testing.T, out string) {
				var result map[string]any
				err := json.Unmarshal([]byte(out), &result)
				require.NoError(t, err)
				assert.Equal(t, float64(456), result["num"])
				assert.Equal(t, "Feature request", result["title"])
				assert.Equal(t, "closed", result["state"])
				labels := result["labels"].([]interface{})
				assert.Len(t, labels, 2)
			},
		},
		{
			name: "closed issue",
			issue: &models.Issue{
				Index: 789,
				Title: "Fixed bug",
				State: constants.StateClosed,
			},
			check: func(t *testing.T, out string) {
				var result map[string]any
				err := json.Unmarshal([]byte(out), &result)
				require.NoError(t, err)
				assert.Equal(t, "closed", result["state"])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.MinimalIssue(tt.issue)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			var buf bytes.Buffer
			buf.ReadFrom(r)
			out := buf.String()

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}

func TestMinimalPR(t *testing.T) {
	tests := []struct {
		name    string
		pr      *models.PullRequest
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name: "open PR",
			pr: &models.PullRequest{
				Index:     100,
				Title:     "Add feature",
				State:     constants.StateOpen,
				Mergeable: true,
			},
			check: func(t *testing.T, out string) {
				var result map[string]any
				err := json.Unmarshal([]byte(out), &result)
				require.NoError(t, err)
				assert.Equal(t, float64(100), result["num"])
				assert.Equal(t, "Add feature", result["title"])
				assert.Equal(t, "open", result["state"])
				assert.Equal(t, true, result["mergeable"])
			},
		},
		{
			name: "PR with labels",
			pr: &models.PullRequest{
				Index:     200,
				Title:     "Fix bug",
				State:     constants.StateClosed,
				Mergeable: false,
				Labels: []*models.Label{
					{Name: "bug"},
					{Name: "urgent"},
				},
			},
			check: func(t *testing.T, out string) {
				var result map[string]any
				err := json.Unmarshal([]byte(out), &result)
				require.NoError(t, err)
				assert.Equal(t, float64(200), result["num"])
				assert.Equal(t, "Fix bug", result["title"])
				assert.Equal(t, "closed", result["state"])
				assert.Equal(t, false, result["mergeable"])
				labels := result["labels"].([]interface{})
				assert.Len(t, labels, 2)
			},
		},
		{
			name: "merged PR",
			pr: &models.PullRequest{
				Index:     300,
				Title:     "Refactor code",
				State:     constants.StateOpen,
				Mergeable: true,
				Labels: []*models.Label{
					{Name: "refactor"},
				},
			},
			check: func(t *testing.T, out string) {
				var result map[string]any
				err := json.Unmarshal([]byte(out), &result)
				require.NoError(t, err)
				assert.Equal(t, float64(300), result["num"])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.MinimalPR(tt.pr)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			var buf bytes.Buffer
			buf.ReadFrom(r)
			out := buf.String()

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}
