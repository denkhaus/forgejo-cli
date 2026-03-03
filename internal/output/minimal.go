// Package output provides minimal output formatting for LLM consumption.
package output

import (
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// MinimalIssue prints minimal issue info as JSON with compact keys.
func (s *outputImpl) MinimalIssue(issue *models.Issue) error {
	return s.Print(map[string]any{
		"num":    issue.Index,
		"title":  issue.Title,
		"state":  string(issue.State),
		"labels": labelNames(issue.Labels),
	})
}

// MinimalPR prints minimal PR info as JSON with compact keys.
func (s *outputImpl) MinimalPR(pr *models.PullRequest) error {
	return s.Print(map[string]any{
		"num":       pr.Index,
		"title":     pr.Title,
		"state":     string(pr.State),
		"mergeable": pr.Mergeable,
		"labels":    labelNames(pr.Labels),
	})
}

// labelNames extracts label names from a slice of labels.
func labelNames(labels []*models.Label) []string {
	if labels == nil {
		return nil
	}
	names := make([]string, 0, len(labels))
	for _, l := range labels {
		names = append(names, l.Name)
	}
	return names
}
