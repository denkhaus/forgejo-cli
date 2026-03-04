// Package output provides JSON output formatting for the CLI (LLM-optimized).
package output

import (
	"encoding/json"
	"os"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/samber/do/v2"
)

// OutputService defines the interface for output formatting.
type OutputService interface {
	// Print outputs data as JSON
	Print(data any) error

	// PrintError outputs an error message to stderr as JSON
	PrintError(err error) error

	// PrintSuccess outputs a success message as JSON
	PrintSuccess(msg string) error

	// PrintIssues prints a list of issues with semi-compact keys for LLM efficiency.
	PrintIssues(issues []*models.Issue) error

	// PrintPullRequests prints a list of PRs with semi-compact keys for LLM efficiency.
	PrintPullRequests(prs []*models.PullRequest) error
}

// outputImpl is the private implementation of OutputService.
type outputImpl struct{}

// Ensure outputImpl implements OutputService at compile time
var _ OutputService = (*outputImpl)(nil)

// ProvideService creates and returns an OutputService instance.
func ProvideService(_ do.Injector) (OutputService, error) {
	return &outputImpl{}, nil
}

// Print outputs data as JSON.
func (p *outputImpl) Print(data any) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// PrintError outputs an error message to stderr as JSON.
func (p *outputImpl) PrintError(err error) error {
	errorResp := map[string]string{
		"error": err.Error(),
	}
	encoder := json.NewEncoder(os.Stderr)
	encoder.SetIndent("", "  ")
	return encoder.Encode(errorResp)
}

// PrintSuccess outputs a success message as JSON.
func (p *outputImpl) PrintSuccess(msg string) error {
	successResp := map[string]string{
		"status":  "success",
		"message": msg,
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(successResp)
}

// PrintIssues prints a list of issues with semi-compact keys for LLM efficiency.
func (p *outputImpl) PrintIssues(issues []*models.Issue) error {
	type IssueCompact struct {
		Num       int64    `json:"num"`
		Title     string   `json:"title"`
		State     string   `json:"state"`
		Labels    []string `json:"labels,omitempty"`
		Assignee  string   `json:"assignee,omitempty"`
		Milestone string   `json:"milestone,omitempty"`
		Created   string   `json:"created,omitempty"`
		Updated   string   `json:"updated,omitempty"`
		Body      string   `json:"body,omitempty"`
	}

	compact := make([]IssueCompact, 0, len(issues))
	for _, issue := range issues {
		c := IssueCompact{
			Num:    issue.Index,
			Title:  issue.Title,
			State:  string(issue.State),
			Labels: shared.Labels2LabelNames(issue.Labels),
			Body:   issue.Body,
		}
		if !issue.Created.IsZero() {
			c.Created = issue.Created.String()
		}
		if !issue.Updated.IsZero() {
			c.Updated = issue.Updated.String()
		}
		if issue.Assignee != nil {
			c.Assignee = issue.Assignee.UserName
		}
		if issue.Milestone != nil {
			c.Milestone = issue.Milestone.Title
		}
		compact = append(compact, c)
	}

	return p.Print(compact)
}

// PrintPullRequests prints a list of PRs with semi-compact keys for LLM efficiency.
func (p *outputImpl) PrintPullRequests(prs []*models.PullRequest) error {
	type PRCompact struct {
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

	compact := make([]PRCompact, 0, len(prs))
	for _, pr := range prs {
		c := PRCompact{
			Num:       pr.Index,
			Title:     pr.Title,
			State:     string(pr.State),
			Mergeable: pr.Mergeable,
			Labels:    shared.Labels2LabelNames(pr.Labels),
			Body:      pr.Body,
		}
		if !pr.Created.IsZero() {
			c.Created = pr.Created.String()
		}
		if !pr.Updated.IsZero() {
			c.Updated = pr.Updated.String()
		}
		if pr.Assignee != nil {
			c.Assignee = pr.Assignee.UserName
		}
		if pr.Milestone != nil {
			c.Milestone = pr.Milestone.Title
		}
		compact = append(compact, c)
	}

	return p.Print(compact)
}
