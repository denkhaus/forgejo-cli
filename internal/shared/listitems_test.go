package shared

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/assert"
)

func TestMapRepoToListItem(t *testing.T) {
	t.Run("full repo", func(t *testing.T) {
		repo := &models.Repository{
			ID:            123,
			FullName:      "owner/repo",
			Description:   "Test repo",
			Private:       true,
			Archived:      false,
			Stars:         42,
			Forks:         10,
			OpenIssues:    5,
			Language:      "Go",
			DefaultBranch: "main",
			HTMLURL:       "https://example.com/owner/repo",
			Owner:         &models.User{UserName: "owner"},
		}
		item := MapRepoToListItem(repo)
		assert.Equal(t, int64(123), item.ID)
		assert.Equal(t, "owner/repo", item.FullName)
		assert.Equal(t, "Test repo", item.Description)
		assert.True(t, item.Private)
		assert.False(t, item.Archived)
		assert.Equal(t, int64(42), item.Stars)
		assert.Equal(t, int64(10), item.Forks)
		assert.Equal(t, int64(5), item.OpenIssues)
		assert.Equal(t, "Go", item.Language)
		assert.Equal(t, "main", item.DefaultBranch)
		assert.Equal(t, "owner", item.Owner)
	})

	t.Run("nil repo", func(t *testing.T) {
		item := MapRepoToListItem(nil)
		assert.Equal(t, RepoListItem{}, item)
	})

	t.Run("repo without owner", func(t *testing.T) {
		repo := &models.Repository{
			ID:       456,
			FullName: "test/repo",
			Owner:    nil,
		}
		item := MapRepoToListItem(repo)
		assert.Equal(t, int64(456), item.ID)
		assert.Empty(t, item.Owner)
	})
}

func TestMapReposToListItems(t *testing.T) {
	t.Run("multiple repos", func(t *testing.T) {
		repos := []*models.Repository{
			{ID: 1, FullName: "owner/repo1"},
			{ID: 2, FullName: "owner/repo2"},
		}
		items := MapReposToListItems(repos)
		assert.Len(t, items, 2)
		assert.Equal(t, int64(1), items[0].ID)
		assert.Equal(t, int64(2), items[1].ID)
	})

	t.Run("nil slice", func(t *testing.T) {
		items := MapReposToListItems(nil)
		assert.Empty(t, items)
	})

	t.Run("empty slice", func(t *testing.T) {
		items := MapReposToListItems([]*models.Repository{})
		assert.Empty(t, items)
	})
}

func TestMapBranchToListItem(t *testing.T) {
	t.Run("nil branch", func(t *testing.T) {
		item := MapBranchToListItem(nil)
		assert.Equal(t, BranchListItem{}, item)
	})

	t.Run("branch without commit", func(t *testing.T) {
		branch := &models.Branch{
			Name:         "dev",
			Protected:    false,
			UserCanPush:  true,
			UserCanMerge: true,
			Commit:       nil,
		}
		item := MapBranchToListItem(branch)
		assert.Equal(t, "dev", item.Name)
		assert.Empty(t, item.SHA)
	})
}

func TestMapBranchesToListItems(t *testing.T) {
	t.Run("multiple branches", func(t *testing.T) {
		branches := []*models.Branch{
			{Name: "main"},
			{Name: "dev"},
		}
		items := MapBranchesToListItems(branches)
		assert.Len(t, items, 2)
		assert.Equal(t, "main", items[0].Name)
		assert.Equal(t, "dev", items[1].Name)
	})

	t.Run("nil slice", func(t *testing.T) {
		items := MapBranchesToListItems(nil)
		assert.Empty(t, items)
	})
}

func TestMapMilestoneToListItem(t *testing.T) {
	t.Run("nil milestone", func(t *testing.T) {
		item := MapMilestoneToListItem(nil)
		assert.Equal(t, MilestoneListItem{}, item)
	})

	t.Run("milestone without deadline", func(t *testing.T) {
		ms := &models.Milestone{
			ID:    200,
			Title: "v2.0",
			State: "closed",
		}
		item := MapMilestoneToListItem(ms)
		assert.Equal(t, int64(200), item.ID)
		assert.Empty(t, item.Deadline)
	})
}

func TestMapMilestonesToListItems(t *testing.T) {
	t.Run("multiple milestones", func(t *testing.T) {
		ms := []*models.Milestone{
			{ID: 1, Title: "v1.0"},
			{ID: 2, Title: "v2.0"},
		}
		items := MapMilestonesToListItems(ms)
		assert.Len(t, items, 2)
	})

	t.Run("nil slice", func(t *testing.T) {
		items := MapMilestonesToListItems(nil)
		assert.Empty(t, items)
	})
}

func TestMapReleaseToListItem(t *testing.T) {
	t.Run("draft prerelease", func(t *testing.T) {
		rel := &models.Release{
			ID:           51,
			TagName:      "v2.0.0-beta",
			Title:        "Beta Release",
			IsDraft:      true,
			IsPrerelease: true,
		}
		item := MapReleaseToListItem(rel)
		assert.True(t, item.Draft)
		assert.True(t, item.Prerelease)
	})

	t.Run("nil release", func(t *testing.T) {
		item := MapReleaseToListItem(nil)
		assert.Equal(t, ReleaseListItem{}, item)
	})
}

func TestMapReleasesToListItems(t *testing.T) {
	t.Run("multiple releases", func(t *testing.T) {
		rs := []*models.Release{
			{ID: 1, TagName: "v1.0"},
			{ID: 2, TagName: "v2.0"},
		}
		items := MapReleasesToListItems(rs)
		assert.Len(t, items, 2)
	})

	t.Run("nil slice", func(t *testing.T) {
		items := MapReleasesToListItems(nil)
		assert.Empty(t, items)
	})
}

func TestMapLabelToListItem(t *testing.T) {
	t.Run("full label", func(t *testing.T) {
		label := &models.Label{
			ID:          10,
			Name:        "bug",
			Color:       "ff0000",
			Description: "Bug report",
			Exclusive:   false,
		}
		item := MapLabelToListItem(label)
		assert.Equal(t, int64(10), item.ID)
		assert.Equal(t, "bug", item.Name)
		assert.Equal(t, "ff0000", item.Color)
		assert.Equal(t, "Bug report", item.Description)
		assert.False(t, item.Exclusive)
	})

	t.Run("exclusive label", func(t *testing.T) {
		label := &models.Label{
			ID:        11,
			Name:      "priority",
			Color:     "0000ff",
			Exclusive: true,
		}
		item := MapLabelToListItem(label)
		assert.True(t, item.Exclusive)
	})

	t.Run("nil label", func(t *testing.T) {
		item := MapLabelToListItem(nil)
		assert.Equal(t, LabelListItem{}, item)
	})
}

func TestMapLabelsToListItems(t *testing.T) {
	t.Run("multiple labels", func(t *testing.T) {
		labels := []*models.Label{
			{ID: 1, Name: "bug"},
			{ID: 2, Name: "enhancement"},
		}
		items := MapLabelsToListItems(labels)
		assert.Len(t, items, 2)
	})

	t.Run("nil slice", func(t *testing.T) {
		items := MapLabelsToListItems(nil)
		assert.Empty(t, items)
	})
}
