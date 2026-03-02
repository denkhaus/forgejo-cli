// Package forgejo provides combined API calls for efficient data fetching.
package forgejo

import (
	"sync"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// IssueDetailed holds an issue with optional comments and dependencies.
type IssueDetailed struct {
	Issue        *models.Issue       `json:"issue"`
	Comments     []*models.Comment   `json:"comments,omitempty"`
	Dependencies *Dependencies       `json:"dependencies,omitempty"`
}

// GetIssueDetailed fetches issue + comments + deps in optimized parallel calls.
func (s *forgejoImpl) GetIssueDetailed(owner, repo string, index int64, includeComments, includeDeps bool) (*IssueDetailed, error) {
	issue, err := s.GetIssue(owner, repo, index)
	if err != nil {
		return nil, err
	}

	result := &IssueDetailed{Issue: issue}

	// Parallel fetch if both needed
	if includeComments && includeDeps {
		var wg sync.WaitGroup
		var comments []*models.Comment
		var deps *Dependencies
		var commentsErr, depsErr error

		wg.Add(2)

		go func() {
			defer wg.Done()
			comments, _, commentsErr = s.client.ListIssueComments(owner, repo, index, forgejo_sdk.ListIssueCommentOptions{
				ListOptions: forgejo_sdk.ListOptions{Page: 1, PageSize: 50},
			})
		}()

		go func() {
			defer wg.Done()
			deps, depsErr = s.GetDependencies(owner, repo, index)
		}()

		wg.Wait()

		if commentsErr != nil {
			return nil, commentsErr
		}
		if depsErr != nil {
			return nil, depsErr
		}

		result.Comments = comments
		result.Dependencies = deps
	} else if includeComments {
		result.Comments, err = s.ListIssueComments(owner, repo, index, forgejo_sdk.ListIssueCommentOptions{
			ListOptions: forgejo_sdk.ListOptions{Page: 1, PageSize: 50},
		})
		if err != nil {
			return nil, err
		}
	} else if includeDeps {
		result.Dependencies, err = s.GetDependencies(owner, repo, index)
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}
