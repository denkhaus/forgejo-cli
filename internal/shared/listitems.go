// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import (
	"time"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// RepoListItem represents a compact repository for list/search commands.
type RepoListItem struct {
	ID            int64  `json:"id"`
	FullName      string `json:"full_name"`
	Description   string `json:"description,omitempty"`
	Private       bool   `json:"private"`
	Archived      bool   `json:"archived,omitempty"`
	Stars         int64  `json:"stars"`
	Forks         int64  `json:"forks"`
	OpenIssues    int64  `json:"open_issues"`
	Language      string `json:"language,omitempty"`
	DefaultBranch string `json:"default_branch,omitempty"`
	HTMLURL       string `json:"html_url,omitempty"`
	Owner         string `json:"owner,omitempty"`
}

// BranchListItem represents a compact branch for list commands.
type BranchListItem struct {
	Name      string `json:"name"`
	Protected bool   `json:"protected"`
	CanPush   bool   `json:"can_push"`
	CanMerge  bool   `json:"can_merge"`
	SHA       string `json:"sha,omitempty"`
}

// MilestoneListItem represents a compact milestone for list commands.
type MilestoneListItem struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	State        string `json:"state"`
	Description  string `json:"description,omitempty"`
	OpenIssues   int64  `json:"open_issues"`
	ClosedIssues int64  `json:"closed_issues"`
	Deadline     string `json:"due_on,omitempty"`
}

// ReleaseListItem represents a compact release for list commands.
type ReleaseListItem struct {
	ID          int64  `json:"id"`
	TagName     string `json:"tag_name"`
	Title       string `json:"title"`
	Draft       bool   `json:"draft"`
	Prerelease  bool   `json:"prerelease"`
	Target      string `json:"target,omitempty"`
	PublishedAt string `json:"published_at,omitempty"`
	HTMLURL     string `json:"html_url,omitempty"`
	Author      string `json:"author,omitempty"`
}

// LabelListItem represents a compact label for list commands.
type LabelListItem struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Color       string `json:"color"`
	Description string `json:"description,omitempty"`
	Exclusive   bool   `json:"exclusive,omitempty"`
}

// MapReposToListItems converts SDK repositories to RepoListItem slices.
// Handles nil slices gracefully.
func MapReposToListItems(repos []*models.Repository) []RepoListItem {
	if repos == nil {
		return []RepoListItem{}
	}
	items := make([]RepoListItem, 0, len(repos))
	for _, r := range repos {
		items = append(items, MapRepoToListItem(r))
	}
	return items
}

// MapRepoToListItem converts a single SDK repository to RepoListItem.
func MapRepoToListItem(r *models.Repository) RepoListItem {
	if r == nil {
		return RepoListItem{}
	}
	item := RepoListItem{
		ID:            r.ID,
		FullName:      r.FullName,
		Description:   r.Description,
		Private:       r.Private,
		Archived:      r.Archived,
		Stars:         r.Stars,
		Forks:         r.Forks,
		OpenIssues:    r.OpenIssues,
		Language:      r.Language,
		DefaultBranch: r.DefaultBranch,
		HTMLURL:       r.HTMLURL,
	}
	if r.Owner != nil {
		item.Owner = r.Owner.UserName
	}
	return item
}

// MapBranchesToListItems converts SDK branches to BranchListItem slices.
// Handles nil slices gracefully.
func MapBranchesToListItems(branches []*models.Branch) []BranchListItem {
	if branches == nil {
		return []BranchListItem{}
	}
	items := make([]BranchListItem, 0, len(branches))
	for _, b := range branches {
		items = append(items, MapBranchToListItem(b))
	}
	return items
}

// MapBranchToListItem converts a single SDK branch to BranchListItem.
func MapBranchToListItem(b *models.Branch) BranchListItem {
	if b == nil {
		return BranchListItem{}
	}
	item := BranchListItem{
		Name:      b.Name,
		Protected: b.Protected,
		CanPush:   b.UserCanPush,
		CanMerge:  b.UserCanMerge,
	}
	if b.Commit != nil {
		item.SHA = b.Commit.ID
	}
	return item
}

// MapMilestonesToListItems converts SDK milestones to MilestoneListItem slices.
// Handles nil slices gracefully.
func MapMilestonesToListItems(ms []*models.Milestone) []MilestoneListItem {
	if ms == nil {
		return []MilestoneListItem{}
	}
	items := make([]MilestoneListItem, 0, len(ms))
	for _, m := range ms {
		items = append(items, MapMilestoneToListItem(m))
	}
	return items
}

// MapMilestoneToListItem converts a single SDK milestone to MilestoneListItem.
func MapMilestoneToListItem(m *models.Milestone) MilestoneListItem {
	if m == nil {
		return MilestoneListItem{}
	}
	item := MilestoneListItem{
		ID:           m.ID,
		Title:        m.Title,
		State:        string(m.State),
		Description:  m.Description,
		OpenIssues:   m.OpenIssues,
		ClosedIssues: m.ClosedIssues,
	}
	if !time.Time(m.Deadline).IsZero() {
		item.Deadline = time.Time(m.Deadline).Format(time.RFC3339)
	}
	return item
}

// MapReleasesToListItems converts SDK releases to ReleaseListItem slices.
// Handles nil slices gracefully.
func MapReleasesToListItems(rs []*models.Release) []ReleaseListItem {
	if rs == nil {
		return []ReleaseListItem{}
	}
	items := make([]ReleaseListItem, 0, len(rs))
	for _, r := range rs {
		items = append(items, MapReleaseToListItem(r))
	}
	return items
}

// MapReleaseToListItem converts a single SDK release to ReleaseListItem.
func MapReleaseToListItem(r *models.Release) ReleaseListItem {
	if r == nil {
		return ReleaseListItem{}
	}
	item := ReleaseListItem{
		ID:         r.ID,
		TagName:    r.TagName,
		Title:      r.Title,
		Draft:      r.IsDraft,
		Prerelease: r.IsPrerelease,
		Target:     r.Target,
		HTMLURL:    r.HTMLURL,
	}
	if !time.Time(r.PublishedAt).IsZero() {
		item.PublishedAt = time.Time(r.PublishedAt).Format(time.RFC3339)
	}
	if r.Author != nil {
		item.Author = r.Author.UserName
	}
	return item
}

// MapLabelsToListItems converts SDK labels to LabelListItem slices.
// Handles nil slices gracefully.
func MapLabelsToListItems(labels []*models.Label) []LabelListItem {
	if labels == nil {
		return []LabelListItem{}
	}
	items := make([]LabelListItem, 0, len(labels))
	for _, l := range labels {
		items = append(items, MapLabelToListItem(l))
	}
	return items
}

// MapLabelToListItem converts a single SDK label to LabelListItem.
func MapLabelToListItem(l *models.Label) LabelListItem {
	if l == nil {
		return LabelListItem{}
	}
	return LabelListItem{
		ID:          l.ID,
		Name:        l.Name,
		Color:       l.Color,
		Description: l.Description,
		Exclusive:   l.Exclusive,
	}
}
