package output

import (
	"os"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintRepos(t *testing.T) {
	tests := []struct {
		name    string
		repos   []*models.Repository
		format  Format
		wantErr bool
	}{
		{
			name: "list of repos",
			repos: []*models.Repository{
				{ID: 1, FullName: "owner/repo1", Private: false, Stars: 10, Forks: 5, OpenIssues: 3},
				{ID: 2, FullName: "owner/repo2", Private: true, Stars: 20, Forks: 8, OpenIssues: 1},
			},
			format: FormatJSON,
		},
		{
			name:   "empty list",
			repos:  []*models.Repository{},
			format: FormatJSON,
		},
		{
			name: "nil repo in list",
			repos: []*models.Repository{
				{ID: 1, FullName: "owner/repo1"},
				nil,
				{ID: 2, FullName: "owner/repo2"},
			},
			format: FormatJSON,
		},
		{
			name: "repo with all fields",
			repos: []*models.Repository{
				{
					ID: 1, FullName: "owner/repo1", Description: "test repo",
					Private: false, Archived: true, Stars: 100, Forks: 50,
					OpenIssues: 10, Language: "Go", DefaultBranch: "main",
					HTMLURL: "https://example.com/owner/repo1",
				},
			},
			format: FormatTable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			_, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintRepos(tt.repos)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

		})
	}
}

func TestPrintBranches(t *testing.T) {
	tests := []struct {
		name     string
		branches []*models.Branch
		format   Format
		wantErr  bool
	}{
		{
			name: "list of branches",
			branches: []*models.Branch{
				{Name: "main", Protected: true},
				{Name: "develop", Protected: false},
			},
			format: FormatJSON,
		},
		{
			name:     "empty list",
			branches: []*models.Branch{},
			format:   FormatJSON,
		},
		{
			name: "nil branch in list",
			branches: []*models.Branch{
				{Name: "main"},
				nil,
				{Name: "develop"},
			},
			format: FormatJSON,
		},
		{
			name: "branch with commit",
			branches: []*models.Branch{
				{Name: "main", Commit: &models.PayloadCommit{ID: "abc123"}},
			},
			format: FormatPlain,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			_, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintBranches(tt.branches)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

		})
	}
}

func TestPrintMilestones(t *testing.T) {
	tests := []struct {
		name       string
		milestones []*models.Milestone
		format     Format
		wantErr    bool
	}{
		{
			name: "list of milestones",
			milestones: []*models.Milestone{
				{ID: 1, Title: "v1.0", State: "open", OpenIssues: 5, ClosedIssues: 10},
				{ID: 2, Title: "v2.0", State: "closed", OpenIssues: 0, ClosedIssues: 20},
			},
			format: FormatJSON,
		},
		{
			name:       "empty list",
			milestones: []*models.Milestone{},
			format:     FormatJSON,
		},
		{
			name: "nil milestone in list",
			milestones: []*models.Milestone{
				{ID: 1, Title: "v1.0"},
				nil,
				{ID: 2, Title: "v2.0"},
			},
			format: FormatJSON,
		},
		{
			name: "milestone with description",
			milestones: []*models.Milestone{
				{ID: 1, Title: "v1.0", State: "open", Description: "First release"},
			},
			format: FormatTable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			_, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintMilestones(tt.milestones)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

		})
	}
}

func TestPrintReleases(t *testing.T) {
	tests := []struct {
		name     string
		releases []*models.Release
		format   Format
		wantErr  bool
	}{
		{
			name: "list of releases",
			releases: []*models.Release{
				{ID: 1, TagName: "v1.0.0", Note: "Version 1.0", IsDraft: false, IsPrerelease: false},
				{ID: 2, TagName: "v2.0.0", Note: "Version 2.0", IsDraft: true, IsPrerelease: false},
			},
			format: FormatJSON,
		},
		{
			name:     "empty list",
			releases: []*models.Release{},
			format:   FormatJSON,
		},
		{
			name: "nil release in list",
			releases: []*models.Release{
				{ID: 1, TagName: "v1.0.0"},
				nil,
				{ID: 2, TagName: "v2.0.0"},
			},
			format: FormatJSON,
		},
		{
			name: "release with all fields",
			releases: []*models.Release{
				{
					ID: 1, TagName: "v1.0.0", Note: "Version 1.0", IsDraft: false,
					IsPrerelease: false,
				},
			},
			format: FormatTable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			_, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintReleases(tt.releases)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

		})
	}
}

func TestPrintLabels(t *testing.T) {
	tests := []struct {
		name    string
		labels  []*models.Label
		format  Format
		wantErr bool
	}{
		{
			name: "list of labels",
			labels: []*models.Label{
				{ID: 1, Name: "bug", Color: "#ff0000", Description: "Bug report"},
				{ID: 2, Name: "enhancement", Color: "#00ff00", Description: "Feature request"},
			},
			format: FormatJSON,
		},
		{
			name:   "empty list",
			labels: []*models.Label{},
			format: FormatJSON,
		},
		{
			name: "nil label in list",
			labels: []*models.Label{
				{ID: 1, Name: "bug"},
				nil,
				{ID: 2, Name: "enhancement"},
			},
			format: FormatJSON,
		},
		{
			name: "label with all fields",
			labels: []*models.Label{
				{ID: 1, Name: "bug", Color: "#ff0000", Description: "Bug report", Exclusive: true},
			},
			format: FormatTable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			_, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintLabels(tt.labels)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestRepoCells(t *testing.T) {
	tests := []struct {
		name  string
		items []shared.RepoListItem
		want  []map[string]string
	}{
		{
			name: "multiple repos",
			items: []shared.RepoListItem{
				{ID: 1, FullName: "owner/repo1", Private: false, Stars: 10},
				{ID: 2, FullName: "owner/repo2", Private: true, Stars: 20},
			},
			want: []map[string]string{
				{"id": "1", "full_name": "owner/repo1", "private": "false", "stars": "10"},
				{"id": "2", "full_name": "owner/repo2", "private": "true", "stars": "20"},
			},
		},
		{
			name:  "empty list",
			items: []shared.RepoListItem{},
			want:  []map[string]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := repoCells(tt.items)
			assert.Equal(t, len(tt.want), len(got))
			for i := range tt.want {
				for k, v := range tt.want[i] {
					assert.Equal(t, v, got[i][k], "key %s at index %d", k, i)
				}
			}
		})
	}
}

func TestBranchCells(t *testing.T) {
	tests := []struct {
		name  string
		items []shared.BranchListItem
		want  []map[string]string
	}{
		{
			name: "multiple branches",
			items: []shared.BranchListItem{
				{Name: "main", Protected: true, CanPush: false, CanMerge: true},
				{Name: "develop", Protected: false, CanPush: true, CanMerge: true},
			},
			want: []map[string]string{
				{"name": "main", "protected": "true", "can_push": "false", "can_merge": "true"},
				{"name": "develop", "protected": "false", "can_push": "true", "can_merge": "true"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := branchCells(tt.items)
			assert.Equal(t, len(tt.want), len(got))
			for i := range tt.want {
				for k, v := range tt.want[i] {
					assert.Equal(t, v, got[i][k])
				}
			}
		})
	}
}

func TestMilestoneCells(t *testing.T) {
	tests := []struct {
		name  string
		items []shared.MilestoneListItem
		want  []map[string]string
	}{
		{
			name: "multiple milestones",
			items: []shared.MilestoneListItem{
				{ID: 1, Title: "v1.0", State: "open", OpenIssues: 5, ClosedIssues: 10},
				{ID: 2, Title: "v2.0", State: "closed", OpenIssues: 0, ClosedIssues: 20},
			},
			want: []map[string]string{
				{"id": "1", "title": "v1.0", "state": "open", "open_issues": "5", "closed_issues": "10"},
				{"id": "2", "title": "v2.0", "state": "closed", "open_issues": "0", "closed_issues": "20"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := milestoneCells(tt.items)
			assert.Equal(t, len(tt.want), len(got))
			for i := range tt.want {
				for k, v := range tt.want[i] {
					assert.Equal(t, v, got[i][k])
				}
			}
		})
	}
}

func TestReleaseCells(t *testing.T) {
	tests := []struct {
		name  string
		items []shared.ReleaseListItem
		want  []map[string]string
	}{
		{
			name: "multiple releases",
			items: []shared.ReleaseListItem{
				{ID: 1, TagName: "v1.0.0", Title: "Version 1.0", Draft: false, Prerelease: false},
				{ID: 2, TagName: "v2.0.0-beta", Title: "Version 2.0", Draft: true, Prerelease: true},
			},
			want: []map[string]string{
				{"id": "1", "tag_name": "v1.0.0", "title": "Version 1.0", "draft": "false", "prerelease": "false"},
				{"id": "2", "tag_name": "v2.0.0-beta", "title": "Version 2.0", "draft": "true", "prerelease": "true"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := releaseCells(tt.items)
			assert.Equal(t, len(tt.want), len(got))
			for i := range tt.want {
				for k, v := range tt.want[i] {
					assert.Equal(t, v, got[i][k])
				}
			}
		})
	}
}

func TestLabelCells(t *testing.T) {
	tests := []struct {
		name  string
		items []shared.LabelListItem
		want  []map[string]string
	}{
		{
			name: "multiple labels",
			items: []shared.LabelListItem{
				{ID: 1, Name: "bug", Color: "#ff0000", Description: "Bug report"},
				{ID: 2, Name: "enhancement", Color: "#00ff00", Description: "Feature request"},
			},
			want: []map[string]string{
				{"id": "1", "name": "bug", "color": "#ff0000", "description": "Bug report"},
				{"id": "2", "name": "enhancement", "color": "#00ff00", "description": "Feature request"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := labelCells(tt.items)
			assert.Equal(t, len(tt.want), len(got))
			for i := range tt.want {
				for k, v := range tt.want[i] {
					assert.Equal(t, v, got[i][k])
				}
			}
		})
	}
}

func TestPrintIssueComments(t *testing.T) {
	tests := []struct {
		name     string
		comments []*models.Comment
		format   Format
		wantErr  bool
	}{
		{
			name: "list of comments",
			comments: []*models.Comment{
				{ID: 1, Body: "first", User: &models.User{UserName: "alice"}},
				{ID: 2, Body: "second", User: &models.User{UserName: "bob"}},
			},
			format: FormatJSON,
		},
		{
			name:     "empty list",
			comments: []*models.Comment{},
			format:   FormatJSON,
		},
		{
			name: "comment without user",
			comments: []*models.Comment{
				{ID: 1, Body: "anon"},
			},
			format: FormatTable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			_, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintIssueComments(tt.comments)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestCommentCells(t *testing.T) {
	tests := []struct {
		name  string
		items []shared.CommentResponse
		want  []map[string]string
	}{
		{
			name: "multiple comments",
			items: []shared.CommentResponse{
				{ID: 1, Body: "first", Author: "alice", CreatedAt: "2026-01-01T00:00:00Z"},
				{ID: 2, Body: "second", Author: "bob", CreatedAt: "2026-01-02T00:00:00Z"},
			},
			want: []map[string]string{
				{"id": "1", "body": "first", "author": "alice", "created_at": "2026-01-01T00:00:00Z"},
				{"id": "2", "body": "second", "author": "bob", "created_at": "2026-01-02T00:00:00Z"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := commentCells(tt.items)
			assert.Equal(t, len(tt.want), len(got))
			for i := range tt.want {
				for k, v := range tt.want[i] {
					assert.Equal(t, v, got[i][k])
				}
			}
		})
	}
}
