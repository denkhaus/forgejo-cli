// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import (
	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

// ForgejoService defines the interface for Forgejo API operations.
type ForgejoService interface {
	// Client returns the underlying Forgejo SDK client for direct API access
	Client() *forgejo_sdk.Client

	// Issue operations
	ListIssues(owner, repo string, opts forgejo_sdk.ListIssueOption) ([]*models.Issue, error)
	GetIssue(owner, repo string, index int64) (*models.Issue, error)
	CreateIssue(owner, repo string, opts forgejo_sdk.CreateIssueOption) (*models.Issue, error)
	UpdateIssue(owner, repo string, index int64, opts forgejo_sdk.EditIssueOption) (*models.Issue, error)

	// Issue comments
	ListIssueComments(owner, repo string, index int64, opts forgejo_sdk.ListIssueCommentOptions) ([]*models.Comment, error)
	CreateIssueComment(owner, repo string, index int64, opts forgejo_sdk.CreateIssueCommentOption) (*models.Comment, error)
	DeleteIssueComment(owner, repo string, commentID int64) error

	// Issue labels
	AddIssueLabels(owner, repo string, index int64, opts models.IssueLabelsOption) ([]*models.Label, error)
	ReplaceIssueLabels(owner, repo string, index int64, opts models.IssueLabelsOption) ([]*models.Label, error)
	RemoveIssueLabel(owner, repo string, index int64, labelID int64) error

	// Issue dependencies
	ListIssueDependencies(owner, repo string, index int64, opts forgejo_sdk.ListDependenciesOptions) ([]*models.Issue, error)
	ListIssueBlockedBy(owner, repo string, index int64) ([]*models.Issue, error)
	CreateIssueDependency(owner, repo string, index int64, dependency int64) error
	RemoveIssueDependency(owner, repo string, index int64, dependency int64) error

	// Smart features
	GetDependencies(owner, repo string, index int64) (*Dependencies, error)
	GetIssueDetailed(owner, repo string, index int64, includeComments, includeDeps bool) (*IssueDetailed, error)

	// Pull request operations
	ListPullRequests(owner, repo string, opts forgejo_sdk.ListPullRequestsOptions) ([]*models.PullRequest, error)
	GetPullRequest(owner, repo string, index int64) (*models.PullRequest, error)
	CreatePullRequest(owner, repo string, opts forgejo_sdk.CreatePullRequestOption) (*models.PullRequest, error)
	UpdatePullRequest(owner, repo string, index int64, opts forgejo_sdk.EditPullRequestOption) (*models.PullRequest, error)
	MergePullRequest(owner, repo string, index int64, opts forgejo_sdk.MergePullRequestOption) (bool, error)
	ListPRCommits(owner, repo string, index int64, opts forgejo_sdk.ListPullRequestCommitsOptions) ([]*models.Commit, error)
	ListPRFiles(owner, repo string, index int64, opts forgejo_sdk.ListPullRequestFilesOptions) ([]*models.ChangedFile, error)
	ListPRReviews(owner, repo string, index int64, opts forgejo_sdk.ListPullReviewsOptions) ([]*models.PullReview, error)

	// PR batching features
	GetPRDetailed(owner, repo string, index int64, includeCommits, includeFiles, includeComments, includeReviews bool) (*PRDetailed, error)
	GetReviewSummary(owner, repo string, index int64) (*ReviewSummary, error)

	// Repository operations
	GetRepo(owner, repo string) (*models.Repository, error)
	ListRepos(opts forgejo_sdk.ListReposOptions) ([]*models.Repository, error)
	CreateRepo(opts forgejo_sdk.CreateRepoOption) (*models.Repository, error)
	ListRepoLabels(owner, repo string, opts forgejo_sdk.ListLabelsOptions) ([]*models.Label, error)

	// Branch operations
	ListBranches(owner, repo string, opts forgejo_sdk.ListRepoBranchesOptions) ([]*models.Branch, error)
	CreateBranch(owner, repo string, opts forgejo_sdk.CreateBranchOption) (*models.Branch, error)
	DeleteBranch(owner, repo string, branch string) error

	// User info
	GetMyUserInfo() (*models.User, error)
}
