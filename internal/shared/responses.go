// Package shared provides common utilities for forgejo-cli commands.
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
		return nil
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
		return nil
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
