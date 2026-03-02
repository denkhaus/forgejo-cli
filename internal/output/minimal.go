// Package output provides minimal output formatting for LLM consumption.
package output

import (
	"fmt"
	"strings"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// MinimalIssue prints minimal issue info for LLM consumption.
func (s *outputImpl) MinimalIssue(issue *models.Issue) error {
	if s.jsonMode {
		return s.Print(map[string]any{
			"number": issue.Index,
			"title":  issue.Title,
			"state":  string(issue.State),
			"labels": labelNames(issue.Labels),
		})
	}

	labels := labelNames(issue.Labels)
	labelStr := ""
	if len(labels) > 0 {
		labelStr = fmt.Sprintf("  [%s]", strings.Join(labels, " "))
	}

	return s.Print(fmt.Sprintf("#%d  %s%s", issue.Index, issue.Title, labelStr))
}

// MinimalPR prints minimal PR info for LLM consumption.
func (s *outputImpl) MinimalPR(pr *models.PullRequest) error {
	if s.jsonMode {
		return s.Print(map[string]any{
			"number":    pr.Index,
			"title":     pr.Title,
			"state":     string(pr.State),
			"mergeable": pr.Mergeable,
			"labels":    labelNames(pr.Labels),
		})
	}

	labels := labelNames(pr.Labels)
	labelStr := ""
	if len(labels) > 0 {
		labelStr = fmt.Sprintf("  [%s]", strings.Join(labels, " "))
	}

	mergeable := ""
	if pr.Mergeable {
		mergeable = "  ✓"
	}

	return s.Print(fmt.Sprintf("#%d  %s%s%s", pr.Index, pr.Title, labelStr, mergeable))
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
