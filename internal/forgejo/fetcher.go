// Package forgejo provides combined API calls for efficient data fetching.
package forgejo

import (
	"sync"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
)

// GetIssueDetailed fetches issue + comments + deps in optimized parallel calls.
func (s *forgejoImpl) GetIssueDetailed(owner, repo string, index int64, includeComments, includeDeps bool) (*shared.IssueDetailed, error) {
	issue, err := s.GetIssue(owner, repo, index)
	if err != nil {
		return nil, err
	}

	result := &shared.IssueDetailed{Issue: issue}

	// Parallel fetch if both needed
	switch {
	case includeComments && includeDeps:
		var wg sync.WaitGroup
		var comments []*models.Comment
		var deps *shared.Dependencies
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
	case includeComments:
		result.Comments, err = s.ListIssueComments(owner, repo, index, forgejo_sdk.ListIssueCommentOptions{
			ListOptions: forgejo_sdk.ListOptions{Page: 1, PageSize: 50},
		})
		if err != nil {
			return nil, err
		}
	case includeDeps:
		result.Dependencies, err = s.GetDependencies(owner, repo, index)
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}

// ListPRReviews lists all reviews for a pull request.
func (s *forgejoImpl) ListPRReviews(owner, repo string, index int64, opts forgejo_sdk.ListPullReviewsOptions) ([]*models.PullReview, error) {
	reviews, _, err := s.client.ListPullReviews(owner, repo, index, opts)
	return reviews, err
}

// GetPRDetailed fetches PR + commits + files + comments + reviews in optimized parallel calls.
func (s *forgejoImpl) GetPRDetailed(owner, repo string, index int64, includeCommits, includeFiles, includeComments, includeReviews bool) (*shared.PRDetailed, error) {
	pr, err := s.GetPullRequest(owner, repo, index)
	if err != nil {
		return nil, err
	}

	result := &shared.PRDetailed{PullRequest: pr}

	// Count how many parallel fetches we need
	needed := 0
	if includeCommits {
		needed++
	}
	if includeFiles {
		needed++
	}
	if includeComments {
		needed++
	}
	if includeReviews {
		needed++
	}

	if needed == 0 {
		return result, nil
	}

	var wg sync.WaitGroup
	wg.Add(needed)

	var commitsErr, filesErr, commentsErr, reviewsErr error

	if includeCommits {
		go func() {
			defer wg.Done()
			result.Commits, commitsErr = s.ListPRCommits(owner, repo, index, forgejo_sdk.ListPullRequestCommitsOptions{})
		}()
	}

	if includeFiles {
		go func() {
			defer wg.Done()
			result.Files, filesErr = s.ListPRFiles(owner, repo, index, forgejo_sdk.ListPullRequestFilesOptions{})
		}()
	}

	if includeComments {
		go func() {
			defer wg.Done()
			result.Comments, commentsErr = s.ListIssueComments(owner, repo, index, forgejo_sdk.ListIssueCommentOptions{
				ListOptions: forgejo_sdk.ListOptions{Page: 1, PageSize: 50},
			})
		}()
	}

	if includeReviews {
		go func() {
			defer wg.Done()
			result.Reviews, reviewsErr = s.ListPRReviews(owner, repo, index, forgejo_sdk.ListPullReviewsOptions{
				ListOptions: forgejo_sdk.ListOptions{Page: 1, PageSize: 50},
			})
		}()
	}

	wg.Wait()

	// Return first error encountered
	if commitsErr != nil {
		return nil, commitsErr
	}
	if filesErr != nil {
		return nil, filesErr
	}
	if commentsErr != nil {
		return nil, commentsErr
	}
	if reviewsErr != nil {
		return nil, reviewsErr
	}

	return result, nil
}

// GetReviewSummary aggregates review state for a PR.
func (s *forgejoImpl) GetReviewSummary(owner, repo string, index int64) (*shared.ReviewSummary, error) {
	reviews, err := s.ListPRReviews(owner, repo, index, forgejo_sdk.ListPullReviewsOptions{
		ListOptions: forgejo_sdk.ListOptions{Page: 1, PageSize: 100},
	})
	if err != nil {
		return nil, err
	}

	summary := &shared.ReviewSummary{}

	for _, review := range reviews {
		summary.Total++
		// Convert to string for comparison since models.ReviewStateType and
		// forgejo_sdk.ReviewStateType are different types from different packages.
		// Note: COMMENT state is informational only, not counted toward approval status.
		state := string(review.State)
		switch state {
		case string(forgejo_sdk.ReviewStateApproved):
			summary.Approved++
		case string(forgejo_sdk.ReviewStateRequestChanges):
			summary.ChangesRequested++
		case string(forgejo_sdk.ReviewStatePending), string(forgejo_sdk.ReviewStateRequestReview):
			summary.Pending++
		}
	}

	// Determine overall state
	switch {
	case summary.Total == 0:
		summary.OverallState = "no_reviews"
	case summary.ChangesRequested > 0:
		summary.OverallState = "changes_requested"
	case summary.Pending > 0:
		summary.OverallState = "pending"
	case summary.Approved > 0:
		summary.OverallState = "approved"
	default:
		summary.OverallState = "no_reviews"
	}

	return summary, nil
}
