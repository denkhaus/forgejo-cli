package output

import (
	"strconv"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
)

// Default column sets for each list type (JSON field keys).
var (
	repoDefaultCols      = []string{"full_name", "private", "stars", "forks", "open_issues"}
	branchDefaultCols    = []string{"name", "protected", "can_push", "can_merge"}
	milestoneDefaultCols = []string{"id", "title", "state", "open_issues", "closed_issues"}
	releaseDefaultCols   = []string{"tag_name", "title", "draft", "prerelease", "published_at"}
	labelDefaultCols     = []string{"id", "name", "color", "description"}
)

// PrintRepos prints a list of repositories (format-aware).
func (p *outputImpl) PrintRepos(repos []*models.Repository) error {
	items := shared.MapReposToListItems(repos)
	return p.renderItems(items, repoDefaultCols, repoCells(items))
}

// PrintBranches prints a list of branches (format-aware).
func (p *outputImpl) PrintBranches(branches []*models.Branch) error {
	items := shared.MapBranchesToListItems(branches)
	return p.renderItems(items, branchDefaultCols, branchCells(items))
}

// PrintMilestones prints a list of milestones (format-aware).
func (p *outputImpl) PrintMilestones(ms []*models.Milestone) error {
	items := shared.MapMilestonesToListItems(ms)
	return p.renderItems(items, milestoneDefaultCols, milestoneCells(items))
}

// PrintReleases prints a list of releases (format-aware).
func (p *outputImpl) PrintReleases(rs []*models.Release) error {
	items := shared.MapReleasesToListItems(rs)
	return p.renderItems(items, releaseDefaultCols, releaseCells(items))
}

// PrintLabels prints a list of labels (format-aware).
func (p *outputImpl) PrintLabels(labels []*models.Label) error {
	items := shared.MapLabelsToListItems(labels)
	return p.renderItems(items, labelDefaultCols, labelCells(items))
}

func repoCells(items []shared.RepoListItem) []map[string]string {
	cells := make([]map[string]string, 0, len(items))
	for _, r := range items {
		cells = append(cells, map[string]string{
			"id":             strconv.FormatInt(r.ID, 10),
			"full_name":      r.FullName,
			"description":    r.Description,
			"private":        strconv.FormatBool(r.Private),
			"archived":       strconv.FormatBool(r.Archived),
			"stars":          strconv.FormatInt(r.Stars, 10),
			"forks":          strconv.FormatInt(r.Forks, 10),
			"open_issues":    strconv.FormatInt(r.OpenIssues, 10),
			"language":       r.Language,
			"default_branch": r.DefaultBranch,
			"html_url":       r.HTMLURL,
			"owner":          r.Owner,
		})
	}
	return cells
}

func branchCells(items []shared.BranchListItem) []map[string]string {
	cells := make([]map[string]string, 0, len(items))
	for _, b := range items {
		cells = append(cells, map[string]string{
			"name":      b.Name,
			"protected": strconv.FormatBool(b.Protected),
			"can_push":  strconv.FormatBool(b.CanPush),
			"can_merge": strconv.FormatBool(b.CanMerge),
			"sha":       b.SHA,
		})
	}
	return cells
}

func milestoneCells(items []shared.MilestoneListItem) []map[string]string {
	cells := make([]map[string]string, 0, len(items))
	for _, m := range items {
		cells = append(cells, map[string]string{
			"id":            strconv.FormatInt(m.ID, 10),
			"title":         m.Title,
			"state":         m.State,
			"description":   m.Description,
			"open_issues":   strconv.FormatInt(m.OpenIssues, 10),
			"closed_issues": strconv.FormatInt(m.ClosedIssues, 10),
			"due_on":        m.Deadline,
		})
	}
	return cells
}

func releaseCells(items []shared.ReleaseListItem) []map[string]string {
	cells := make([]map[string]string, 0, len(items))
	for _, r := range items {
		cells = append(cells, map[string]string{
			"id":           strconv.FormatInt(r.ID, 10),
			"tag_name":     r.TagName,
			"title":        r.Title,
			"draft":        strconv.FormatBool(r.Draft),
			"prerelease":   strconv.FormatBool(r.Prerelease),
			"target":       r.Target,
			"published_at": r.PublishedAt,
			"html_url":     r.HTMLURL,
			"author":       r.Author,
		})
	}
	return cells
}

func labelCells(items []shared.LabelListItem) []map[string]string {
	cells := make([]map[string]string, 0, len(items))
	for _, l := range items {
		cells = append(cells, map[string]string{
			"id":          strconv.FormatInt(l.ID, 10),
			"name":        l.Name,
			"color":       l.Color,
			"description": l.Description,
			"exclusive":   strconv.FormatBool(l.Exclusive),
		})
	}
	return cells
}
