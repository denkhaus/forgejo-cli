package output

import (
	"strconv"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
)

// Default column sets for each list type (JSON field keys).
var (
	repoDefaultCols      = []string{FieldFullName, FieldPrivate, FieldStars, "forks", FieldOpenIssues}
	branchDefaultCols    = []string{FieldName, FieldProtected, FieldCanPush, FieldCanMerge}
	milestoneDefaultCols = []string{"id", FieldTitle, FieldState, FieldOpenIssues, FieldClosedIssues}
	releaseDefaultCols   = []string{FieldTagName, FieldTitle, FieldDraft, FieldPrerelease, "published_at"}
	labelDefaultCols     = []string{"id", FieldName, FieldColor, FieldDescription}
	commentDefaultCols   = []string{"id", FieldAuthor, FieldCreatedAt}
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

// PrintIssueComments prints a list of issue/PR comments (format-aware).
func (p *outputImpl) PrintIssueComments(comments []*models.Comment) error {
	items := shared.MapComments(comments)
	return p.renderItems(items, commentDefaultCols, commentCells(items))
}

func repoCells(items []shared.RepoListItem) []map[string]string {
	cells := make([]map[string]string, 0, len(items))
	for _, r := range items {
		cells = append(cells, map[string]string{
			"id":             strconv.FormatInt(r.ID, 10),
			FieldFullName:    r.FullName,
			FieldDescription: r.Description,
			FieldPrivate:     strconv.FormatBool(r.Private),
			"archived":       strconv.FormatBool(r.Archived),
			FieldStars:       strconv.FormatInt(r.Stars, 10),
			"forks":          strconv.FormatInt(r.Forks, 10),
			FieldOpenIssues:  strconv.FormatInt(r.OpenIssues, 10),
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
			FieldName:      b.Name,
			FieldProtected: strconv.FormatBool(b.Protected),
			FieldCanPush:   strconv.FormatBool(b.CanPush),
			FieldCanMerge:  strconv.FormatBool(b.CanMerge),
			"sha":          b.SHA,
		})
	}
	return cells
}

func milestoneCells(items []shared.MilestoneListItem) []map[string]string {
	cells := make([]map[string]string, 0, len(items))
	for _, m := range items {
		cells = append(cells, map[string]string{
			"id":              strconv.FormatInt(m.ID, 10),
			FieldTitle:        m.Title,
			FieldState:        m.State,
			FieldDescription:  m.Description,
			FieldOpenIssues:   strconv.FormatInt(m.OpenIssues, 10),
			FieldClosedIssues: strconv.FormatInt(m.ClosedIssues, 10),
			"due_on":          m.Deadline,
		})
	}
	return cells
}

func releaseCells(items []shared.ReleaseListItem) []map[string]string {
	cells := make([]map[string]string, 0, len(items))
	for _, r := range items {
		cells = append(cells, map[string]string{
			"id":            strconv.FormatInt(r.ID, 10),
			FieldTagName:    r.TagName,
			FieldTitle:      r.Title,
			FieldDraft:      strconv.FormatBool(r.Draft),
			FieldPrerelease: strconv.FormatBool(r.Prerelease),
			"target":        r.Target,
			"published_at":  r.PublishedAt,
			"html_url":      r.HTMLURL,
			FieldAuthor:     r.Author,
		})
	}
	return cells
}

func labelCells(items []shared.LabelListItem) []map[string]string {
	cells := make([]map[string]string, 0, len(items))
	for _, l := range items {
		cells = append(cells, map[string]string{
			"id":             strconv.FormatInt(l.ID, 10),
			FieldName:        l.Name,
			FieldColor:       l.Color,
			FieldDescription: l.Description,
			"exclusive":      strconv.FormatBool(l.Exclusive),
		})
	}
	return cells
}

func commentCells(items []shared.CommentResponse) []map[string]string {
	cells := make([]map[string]string, 0, len(items))
	for _, c := range items {
		cells = append(cells, map[string]string{
			"id":           strconv.FormatInt(c.ID, 10),
			FieldBody:      c.Body,
			FieldAuthor:    c.Author,
			FieldCreatedAt: c.CreatedAt,
		})
	}
	return cells
}
