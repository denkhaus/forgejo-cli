// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import (
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// IssueListItem represents a compact issue for list/view commands.
// Used by CLI output and integration tests.
type IssueListItem struct {
	Num       int64    `json:"num"`
	Title     string   `json:"title"`
	State     string   `json:"state"`
	Labels    []string `json:"labels,omitempty"`
	Author    string   `json:"author,omitempty"`
	Assignee  string   `json:"assignee,omitempty"`
	Milestone string   `json:"milestone,omitempty"`
	Created   string   `json:"created,omitempty"`
	Updated   string   `json:"updated,omitempty"`
	Body      string   `json:"body,omitempty"`
}

// PRListItem represents a compact pull request for list commands.
// Used by CLI output and integration tests.
type PRListItem struct {
	Num       int64    `json:"num"`
	Title     string   `json:"title"`
	State     string   `json:"state"`
	Mergeable bool     `json:"mergeable"`
	Labels    []string `json:"labels,omitempty"`
	Assignee  string   `json:"assignee,omitempty"`
	Milestone string   `json:"milestone,omitempty"`
	Created   string   `json:"created,omitempty"`
	Updated   string   `json:"updated,omitempty"`
	Body      string   `json:"body,omitempty"`
}

// LabelOperationResponse represents the result of a label operation.
// Used by issue/PR label commands for consistent output.
type LabelOperationResponse struct {
	Status  string   `json:"status"`
	Action  string   `json:"action,omitempty"`
	Num     int64    `json:"num"`
	Labels  []string `json:"labels,omitempty"`
	From    string   `json:"from,omitempty"`
	To      string   `json:"to,omitempty"`
	Message string   `json:"message,omitempty"`
}

// MapIssuesToListItems converts SDK issues to IssueListItem slices.
// Handles nil slices gracefully.
func MapIssuesToListItems(issues []*models.Issue) []IssueListItem {
	if issues == nil {
		return []IssueListItem{}
	}
	items := make([]IssueListItem, 0, len(issues))
	for _, issue := range issues {
		items = append(items, MapIssueToListItem(issue))
	}
	return items
}

// MapIssueToListItem converts a single SDK issue to IssueListItem.
func MapIssueToListItem(issue *models.Issue) IssueListItem {
	if issue == nil {
		return IssueListItem{}
	}

	item := IssueListItem{
		Num:    issue.Index,
		Title:  issue.Title,
		State:  string(issue.State),
		Labels: Labels2LabelNames(issue.Labels),
		Body:   issue.Body,
	}

	if !issue.Created.IsZero() {
		item.Created = issue.Created.String()
	}
	if !issue.Updated.IsZero() {
		item.Updated = issue.Updated.String()
	}
	if issue.Assignee != nil {
		item.Assignee = issue.Assignee.UserName
	}
	if issue.User != nil {
		item.Author = issue.User.UserName
	}
	if issue.Milestone != nil {
		item.Milestone = issue.Milestone.Title
	}

	return item
}

// MapPullRequestsToListItems converts SDK PRs to PRListItem slices.
// Handles nil slices gracefully.
func MapPullRequestsToListItems(prs []*models.PullRequest) []PRListItem {
	if prs == nil {
		return []PRListItem{}
	}
	items := make([]PRListItem, 0, len(prs))
	for _, pr := range prs {
		items = append(items, MapPullRequestToListItem(pr))
	}
	return items
}

// MapPullRequestToListItem converts a single SDK PR to PRListItem.
func MapPullRequestToListItem(pr *models.PullRequest) PRListItem {
	if pr == nil {
		return PRListItem{}
	}

	item := PRListItem{
		Num:       pr.Index,
		Title:     pr.Title,
		State:     string(pr.State),
		Mergeable: pr.Mergeable,
		Labels:    Labels2LabelNames(pr.Labels),
		Body:      pr.Body,
	}

	if !pr.Created.IsZero() {
		item.Created = pr.Created.String()
	}
	if !pr.Updated.IsZero() {
		item.Updated = pr.Updated.String()
	}
	if pr.Assignee != nil {
		item.Assignee = pr.Assignee.UserName
	}
	if pr.Milestone != nil {
		item.Milestone = pr.Milestone.Title
	}

	return item
}

// CommentResponse represents a comment in CLI output.
// Used by issue/PR view commands.
type CommentResponse struct {
	ID        int64  `json:"id"`
	Body      string `json:"body"`
	Author    string `json:"author,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

// DependenciesResponse represents issue dependencies in CLI output.
// Used by issue view command.
type DependenciesResponse struct {
	BlockedBy []int64 `json:"blocked_by"`
	Blocking  []int64 `json:"blocking"`
}

// IssueViewResponse represents an issue view with optional details.
// Used by issue view command and integration tests.
type IssueViewResponse struct {
	Num    int64    `json:"num"`
	Title  string   `json:"title"`
	State  string   `json:"state"`
	Body   string   `json:"body,omitempty"`
	Labels []string `json:"labels,omitempty"`
	Author string   `json:"author,omitempty"`

	// Optional details
	Comments     []CommentResponse     `json:"comments,omitempty"`
	Dependencies *DependenciesResponse `json:"deps,omitempty"`
}

// MapComments converts SDK comments to CommentResponse slices.
// Handles nil slices gracefully.
func MapComments(comments []*models.Comment) []CommentResponse {
	if comments == nil {
		return []CommentResponse{}
	}
	result := make([]CommentResponse, 0, len(comments))
	for _, comment := range comments {
		if comment == nil {
			continue
		}
		cr := CommentResponse{
			ID:   comment.ID,
			Body: comment.Body,
		}
		if comment.User != nil {
			cr.Author = comment.User.UserName
		}
		if !comment.Created.IsZero() {
			cr.CreatedAt = comment.Created.String()
		}
		result = append(result, cr)
	}
	return result
}

// MapDependencies converts internal Dependencies to DependenciesResponse.
// Returns nil if deps is nil.
func MapDependencies(deps *Dependencies) *DependenciesResponse {
	if deps == nil {
		return nil
	}
	return &DependenciesResponse{
		BlockedBy: deps.BlockedBy,
		Blocking:  deps.Blocking,
	}
}

// CommitResponse represents a commit in CLI output.
// Used by PR view command.
type CommitResponse struct {
	SHA       string `json:"sha,omitempty"`
	Message   string `json:"message,omitempty"`
	Author    string `json:"author,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
	HTMLURL   string `json:"html_url,omitempty"`
}

// FileResponse represents a changed file in CLI output.
// Used by PR view command.
type FileResponse struct {
	Filename  string `json:"filename,omitempty"`
	Status    string `json:"status,omitempty"`
	Additions int64  `json:"additions,omitempty"`
	Deletions int64  `json:"deletions,omitempty"`
	Changes   int64  `json:"changes,omitempty"`
}

// PRViewResponse represents a PR view with optional details.
// Used by PR view command and integration tests.
type PRViewResponse struct {
	Num       int64  `json:"num"`
	Title     string `json:"title"`
	State     string `json:"state"`
	Body      string `json:"body,omitempty"`
	Merged    bool   `json:"merged"`
	Mergeable bool   `json:"mergeable"`
	Author    string `json:"author,omitempty"`
	Head      string `json:"head,omitempty"`
	Base      string `json:"base,omitempty"`

	// Optional details
	Commits  []CommitResponse  `json:"commits,omitempty"`
	Files    []FileResponse    `json:"files,omitempty"`
	Comments []CommentResponse `json:"comments,omitempty"`
	Reviews  *ReviewSummary    `json:"reviews,omitempty"`
}

// MapCommits converts SDK commits to CommitResponse slices.
// Handles nil slices gracefully.
func MapCommits(commits []*models.Commit) []CommitResponse {
	if commits == nil {
		return nil
	}
	result := make([]CommitResponse, 0, len(commits))
	for _, commit := range commits {
		if commit == nil {
			continue
		}
		cr := CommitResponse{
			SHA:     commit.SHA,
			HTMLURL: commit.HTMLURL,
		}
		if commit.Commit != nil {
			cr.Message = commit.Commit.Message
		}
		if commit.Author != nil {
			cr.Author = commit.Author.UserName
		}
		if !commit.Created.IsZero() {
			cr.CreatedAt = commit.Created.String()
		}
		result = append(result, cr)
	}
	return result
}

// MapFiles converts SDK changed files to FileResponse slices.
// Handles nil slices gracefully.
func MapFiles(files []*models.ChangedFile) []FileResponse {
	if files == nil {
		return nil
	}
	result := make([]FileResponse, 0, len(files))
	for _, file := range files {
		if file == nil {
			continue
		}
		result = append(result, FileResponse{
			Filename:  file.Filename,
			Status:    file.Status,
			Additions: file.Additions,
			Deletions: file.Deletions,
			Changes:   file.Changes,
		})
	}
	return result
}
