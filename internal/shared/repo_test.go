package shared

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseRepoRef(t *testing.T) {
	tests := []struct {
		name        string
		ref         string
		wantOwner   string
		wantRepo    string
		wantErr     bool
		errContains string
	}{
		{
			name:      "valid owner/repo",
			ref:       "owner/repo",
			wantOwner: "owner",
			wantRepo:  "repo",
		},
		{
			name:      "valid org/repo",
			ref:       "organization/repository",
			wantOwner: "organization",
			wantRepo:  "repository",
		},
		{
			name:      "valid with numbers",
			ref:       "user123/repo456",
			wantOwner: "user123",
			wantRepo:  "repo456",
		},
		{
			name:      "valid with hyphens",
			ref:       "user-name/repo-name",
			wantOwner: "user-name",
			wantRepo:  "repo-name",
		},
		{
			name:      "valid with underscores",
			ref:       "user_name/repo_name",
			wantOwner: "user_name",
			wantRepo:  "repo_name",
		},
		{
			name:        "missing slash",
			ref:         "owner",
			wantErr:     true,
			errContains: "invalid repository format",
		},
		{
			name:        "empty string",
			ref:         "",
			wantErr:     true,
			errContains: "invalid repository format",
		},
		{
			name:        "multiple slashes",
			ref:         "owner/repo/extra",
			wantErr:     true,
			errContains: "invalid repository format",
		},
		{
			name:      "trailing slash",
			ref:       "owner/",
			wantOwner: "owner",
			wantRepo:  "",
		},
		{
			name:      "leading slash",
			ref:       "/repo",
			wantOwner: "",
			wantRepo:  "repo",
		},
		{
			name:        "only slashes",
			ref:         "//",
			wantErr:     true,
			errContains: "invalid repository format",
		},
		{
			name:      "single character owner/repo",
			ref:       "a/b",
			wantOwner: "a",
			wantRepo:  "b",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			owner, repo, err := ParseRepoRef(tt.ref)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantOwner, owner)
				assert.Equal(t, tt.wantRepo, repo)
			}
		})
	}
}
