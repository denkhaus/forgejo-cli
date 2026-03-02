// Package forgejo provides the Forgejo API client wrapper for the CLI.
package forgejo

import (
	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/samber/do/v2"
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

// forgejoImpl is the private implementation of ForgejoService.
type forgejoImpl struct {
	client *forgejo_sdk.Client
}

// Ensure forgejoImpl implements ForgejoService at compile time
var _ ForgejoService = (*forgejoImpl)(nil)

// ProvideService creates and returns a ForgejoService instance.
func ProvideService(injector do.Injector) (ForgejoService, error) {
	cfg := do.MustInvoke[config.ConfigService](injector)

	client, err := forgejo_sdk.NewClient(
		cfg.GetForgejoURL(),
		forgejo_sdk.SetToken(cfg.GetForgejoToken()),
	)
	if err != nil {
		return nil, err
	}

	return &forgejoImpl{client: client}, nil
}

// Client returns the underlying Forgejo SDK client.
func (p *forgejoImpl) Client() *forgejo_sdk.Client {
	return p.client
}

// Issue operations

func (p *forgejoImpl) ListIssues(owner, repo string, opts forgejo_sdk.ListIssueOption) ([]*models.Issue, error) {
	issues, _, err := p.client.ListRepoIssues(owner, repo, opts)
	return issues, err
}

func (p *forgejoImpl) GetIssue(owner, repo string, index int64) (*models.Issue, error) {
	issue, _, err := p.client.GetIssue(owner, repo, index)
	return issue, err
}

func (p *forgejoImpl) CreateIssue(owner, repo string, opts forgejo_sdk.CreateIssueOption) (*models.Issue, error) {
	issue, _, err := p.client.CreateIssue(owner, repo, opts)
	return issue, err
}

func (p *forgejoImpl) UpdateIssue(owner, repo string, index int64, opts forgejo_sdk.EditIssueOption) (*models.Issue, error) {
	issue, _, err := p.client.EditIssue(owner, repo, index, opts)
	return issue, err
}

// Issue comments

func (p *forgejoImpl) ListIssueComments(owner, repo string, index int64, opts forgejo_sdk.ListIssueCommentOptions) ([]*models.Comment, error) {
	comments, _, err := p.client.ListIssueComments(owner, repo, index, opts)
	return comments, err
}

func (p *forgejoImpl) CreateIssueComment(owner, repo string, index int64, opts forgejo_sdk.CreateIssueCommentOption) (*models.Comment, error) {
	comment, _, err := p.client.CreateIssueComment(owner, repo, index, opts)
	return comment, err
}

func (p *forgejoImpl) DeleteIssueComment(owner, repo string, commentID int64) error {
	_, err := p.client.DeleteIssueComment(owner, repo, commentID)
	return err
}

// Issue labels

func (p *forgejoImpl) AddIssueLabels(owner, repo string, index int64, opts models.IssueLabelsOption) ([]*models.Label, error) {
	labels, _, err := p.client.AddIssueLabels(owner, repo, index, opts)
	return labels, err
}

func (p *forgejoImpl) ReplaceIssueLabels(owner, repo string, index int64, opts models.IssueLabelsOption) ([]*models.Label, error) {
	labels, _, err := p.client.ReplaceIssueLabels(owner, repo, index, opts)
	return labels, err
}

func (p *forgejoImpl) RemoveIssueLabel(owner, repo string, index int64, labelID int64) error {
	_, err := p.client.DeleteIssueLabel(owner, repo, index, labelID)
	return err
}

// Issue dependencies

func (p *forgejoImpl) ListIssueDependencies(owner, repo string, index int64, opts forgejo_sdk.ListDependenciesOptions) ([]*models.Issue, error) {
	issues, _, err := p.client.ListIssueDependencies(owner, repo, index, opts)
	return issues, err
}

func (p *forgejoImpl) ListIssueBlockedBy(owner, repo string, index int64) ([]*models.Issue, error) {
	issues, _, err := p.client.ListBlockedIssues(owner, repo, index)
	return issues, err
}

func (p *forgejoImpl) CreateIssueDependency(owner, repo string, index int64, dependency int64) error {
	_, err := p.client.CreateIssueDependency(owner, repo, index, forgejo_sdk.CreateIssueDependencyOption{
		NewDependency: dependency,
	})
	return err
}

func (p *forgejoImpl) RemoveIssueDependency(owner, repo string, index int64, dependency int64) error {
	_, err := p.client.RemoveIssueDependency(owner, repo, index, dependency)
	return err
}

// Pull request operations

func (p *forgejoImpl) ListPullRequests(owner, repo string, opts forgejo_sdk.ListPullRequestsOptions) ([]*models.PullRequest, error) {
	prs, _, err := p.client.ListRepoPullRequests(owner, repo, opts)
	return prs, err
}

func (p *forgejoImpl) GetPullRequest(owner, repo string, index int64) (*models.PullRequest, error) {
	pr, _, err := p.client.GetPullRequest(owner, repo, index)
	return pr, err
}

func (p *forgejoImpl) CreatePullRequest(owner, repo string, opts forgejo_sdk.CreatePullRequestOption) (*models.PullRequest, error) {
	pr, _, err := p.client.CreatePullRequest(owner, repo, opts)
	return pr, err
}

func (p *forgejoImpl) UpdatePullRequest(owner, repo string, index int64, opts forgejo_sdk.EditPullRequestOption) (*models.PullRequest, error) {
	pr, _, err := p.client.EditPullRequest(owner, repo, index, opts)
	return pr, err
}

func (p *forgejoImpl) MergePullRequest(owner, repo string, index int64, opts forgejo_sdk.MergePullRequestOption) (bool, error) {
	merged, _, err := p.client.MergePullRequest(owner, repo, index, opts)
	return merged, err
}

func (p *forgejoImpl) ListPRCommits(owner, repo string, index int64, opts forgejo_sdk.ListPullRequestCommitsOptions) ([]*models.Commit, error) {
	commits, _, err := p.client.ListPullRequestCommits(owner, repo, index, opts)
	return commits, err
}

func (p *forgejoImpl) ListPRFiles(owner, repo string, index int64, opts forgejo_sdk.ListPullRequestFilesOptions) ([]*models.ChangedFile, error) {
	files, _, err := p.client.ListPullRequestFiles(owner, repo, index, opts)
	return files, err
}

// Repository operations

func (p *forgejoImpl) GetRepo(owner, repo string) (*models.Repository, error) {
	repository, _, err := p.client.GetRepo(owner, repo)
	return repository, err
}

func (p *forgejoImpl) ListRepos(opts forgejo_sdk.ListReposOptions) ([]*models.Repository, error) {
	repos, _, err := p.client.ListMyRepos(opts)
	return repos, err
}

func (p *forgejoImpl) CreateRepo(opts forgejo_sdk.CreateRepoOption) (*models.Repository, error) {
	repo, _, err := p.client.CreateRepo(opts)
	return repo, err
}

func (p *forgejoImpl) ListRepoLabels(owner, repo string, opts forgejo_sdk.ListLabelsOptions) ([]*models.Label, error) {
	labels, _, err := p.client.ListRepoLabels(owner, repo, opts)
	return labels, err
}

// Branch operations

func (p *forgejoImpl) ListBranches(owner, repo string, opts forgejo_sdk.ListRepoBranchesOptions) ([]*models.Branch, error) {
	branches, _, err := p.client.ListRepoBranches(owner, repo, opts)
	return branches, err
}

func (p *forgejoImpl) CreateBranch(owner, repo string, opts forgejo_sdk.CreateBranchOption) (*models.Branch, error) {
	branch, _, err := p.client.CreateBranch(owner, repo, opts)
	return branch, err
}

func (p *forgejoImpl) DeleteBranch(owner, repo string, branch string) error {
	_, _, err := p.client.DeleteRepoBranch(owner, repo, branch)
	return err
}

// User info

func (p *forgejoImpl) GetMyUserInfo() (*models.User, error) {
	user, _, err := p.client.GetMyUserInfo()
	return user, err
}
