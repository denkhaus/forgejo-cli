// Package output provides minimal output formatting for LLM consumption.
package output

import (
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
)

// MinimalIssue prints minimal issue info as JSON with compact keys.
func (s *outputImpl) MinimalIssue(issue *models.Issue) error {
	return s.Print(map[string]any{
		"num":    issue.Index,
		"title":  issue.Title,
		"state":  string(issue.State),
		"labels": shared.Labels2LabelNames(issue.Labels),
	})
}

// MinimalPR prints minimal PR info as JSON with compact keys.
func (s *outputImpl) MinimalPR(pr *models.PullRequest) error {
	return s.Print(map[string]any{
		"num":       pr.Index,
		"title":     pr.Title,
		"state":     string(pr.State),
		"mergeable": pr.Mergeable,
		"labels":    shared.Labels2LabelNames(pr.Labels),
	})
}
