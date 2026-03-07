package pr

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
)

func TestFilterPRsByLabels(t *testing.T) {
	tests := []struct {
		name         string
		prs          []*models.PullRequest
		hasLabel     string
		missingLabel string
		expectedLen  int
	}{
		{
			name: "filter by has-label only",
			prs: []*models.PullRequest{
				{
					Index:  1,
					Labels: []*models.Label{{Name: "ready-to-review"}},
				},
				{
					Index:  2,
					Labels: []*models.Label{{Name: "bug"}},
				},
				{
					Index:  3,
					Labels: []*models.Label{},
				},
			},
			hasLabel:    "ready-to-review",
			expectedLen: 1,
		},
		{
			name: "filter by missing-label only",
			prs: []*models.PullRequest{
				{
					Index:  1,
					Labels: []*models.Label{{Name: "merged"}},
				},
				{
					Index:  2,
					Labels: []*models.Label{{Name: "ready-to-review"}},
				},
			},
			missingLabel: "merged",
			expectedLen:  1,
		},
		{
			name: "filter by both has-label and missing-label",
			prs: []*models.PullRequest{
				{
					Index:  1,
					Labels: []*models.Label{{Name: "ready-to-review"}, {Name: "bug"}},
				},
				{
					Index:  2,
					Labels: []*models.Label{{Name: "ready-to-review"}, {Name: "merged"}},
				},
				{
					Index:  3,
					Labels: []*models.Label{{Name: "bug"}},
				},
			},
			hasLabel:     "ready-to-review",
			missingLabel: "merged",
			expectedLen:  1,
		},
		{
			name: "no filters returns all",
			prs: []*models.PullRequest{
				{Index: 1, Labels: []*models.Label{{Name: "bug"}}},
				{Index: 2, Labels: []*models.Label{{Name: "feature"}}},
			},
			expectedLen: 2,
		},
		{
			name:         "empty list returns empty",
			prs:          []*models.PullRequest{},
			hasLabel:     "any-label",
			missingLabel: "",
			expectedLen:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterPRsByLabels(tt.prs, tt.hasLabel, tt.missingLabel)
			if len(result) != tt.expectedLen {
				t.Errorf("expected %d PRs, got %d", tt.expectedLen, len(result))
			}
		})
	}
}

func TestFilterPRsByMergeable(t *testing.T) {
	tests := []struct {
		name        string
		prs         []*models.PullRequest
		expectedLen int
	}{
		{
			name: "filters only mergeable and not merged",
			prs: []*models.PullRequest{
				{
					Index:     1,
					Mergeable: true,
					HasMerged: false,
				},
				{
					Index:     2,
					Mergeable: false,
					HasMerged: false,
				},
				{
					Index:     3,
					Mergeable: true,
					HasMerged: true,
				},
				{
					Index:     4,
					Mergeable: false,
					HasMerged: true,
				},
			},
			expectedLen: 1,
		},
		{
			name:        "empty list returns empty",
			prs:         []*models.PullRequest{},
			expectedLen: 0,
		},
		{
			name: "all mergeable returns all",
			prs: []*models.PullRequest{
				{Index: 1, Mergeable: true, HasMerged: false},
				{Index: 2, Mergeable: true, HasMerged: false},
			},
			expectedLen: 2,
		},
		{
			name: "none mergeable returns empty",
			prs: []*models.PullRequest{
				{Index: 1, Mergeable: false, HasMerged: false},
				{Index: 2, Mergeable: true, HasMerged: true},
			},
			expectedLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterPRsByMergeable(tt.prs)
			if len(result) != tt.expectedLen {
				t.Errorf("expected %d PRs, got %d", tt.expectedLen, len(result))
			}
		})
	}
}

// mockForgejoService implements shared.ForgejoService for testing
type mockForgejoService struct {
	getPRDetailed    func(owner, repo string, index int64, includeCommits, includeFiles, includeComments, includeReviews bool) (*shared.PRDetailed, error)
	getReviewSummary func(owner, repo string, index int64) (*shared.ReviewSummary, error)
}

func (m *mockForgejoService) Client() *forgejo_sdk.Client { return nil }
func (m *mockForgejoService) ListIssues(owner, repo string, opts forgejo_sdk.ListIssueOption) ([]*models.Issue, error) {
	return nil, nil
}
func (m *mockForgejoService) GetIssue(owner, repo string, index int64) (*models.Issue, error) {
	return nil, nil
}
func (m *mockForgejoService) CreateIssue(owner, repo string, opts forgejo_sdk.CreateIssueOption) (*models.Issue, error) {
	return nil, nil
}
func (m *mockForgejoService) UpdateIssue(owner, repo string, index int64, opts forgejo_sdk.EditIssueOption) (*models.Issue, error) {
	return nil, nil
}
func (m *mockForgejoService) ListIssueComments(owner, repo string, index int64, opts forgejo_sdk.ListIssueCommentOptions) ([]*models.Comment, error) {
	return nil, nil
}
func (m *mockForgejoService) CreateIssueComment(owner, repo string, index int64, opts forgejo_sdk.CreateIssueCommentOption) (*models.Comment, error) {
	return nil, nil
}
func (m *mockForgejoService) DeleteIssueComment(owner, repo string, commentID int64) error {
	return nil
}
func (m *mockForgejoService) AddIssueLabels(owner, repo string, index int64, opts models.IssueLabelsOption) ([]*models.Label, error) {
	return nil, nil
}
func (m *mockForgejoService) ReplaceIssueLabels(owner, repo string, index int64, opts models.IssueLabelsOption) ([]*models.Label, error) {
	return nil, nil
}
func (m *mockForgejoService) RemoveIssueLabel(owner, repo string, index int64, labelID int64) error {
	return nil
}
func (m *mockForgejoService) ListIssueDependencies(owner, repo string, index int64, opts forgejo_sdk.ListDependenciesOptions) ([]*models.Issue, error) {
	return nil, nil
}
func (m *mockForgejoService) ListIssueBlockedBy(owner, repo string, index int64) ([]*models.Issue, error) {
	return nil, nil
}
func (m *mockForgejoService) CreateIssueDependency(owner, repo string, index int64, dependency int64) error {
	return nil
}
func (m *mockForgejoService) RemoveIssueDependency(owner, repo string, index int64, dependency int64) error {
	return nil
}
func (m *mockForgejoService) GetDependencies(owner, repo string, index int64) (*shared.Dependencies, error) {
	return nil, nil
}
func (m *mockForgejoService) GetIssueDetailed(owner, repo string, index int64, includeComments, includeDeps bool) (*shared.IssueDetailed, error) {
	return nil, nil
}
func (m *mockForgejoService) ListPullRequests(owner, repo string, opts forgejo_sdk.ListPullRequestsOptions) ([]*models.PullRequest, error) {
	return nil, nil
}
func (m *mockForgejoService) GetPullRequest(owner, repo string, index int64) (*models.PullRequest, error) {
	return nil, nil
}
func (m *mockForgejoService) CreatePullRequest(owner, repo string, opts forgejo_sdk.CreatePullRequestOption) (*models.PullRequest, error) {
	return nil, nil
}
func (m *mockForgejoService) UpdatePullRequest(owner, repo string, index int64, opts forgejo_sdk.EditPullRequestOption) (*models.PullRequest, error) {
	return nil, nil
}
func (m *mockForgejoService) MergePullRequest(owner, repo string, index int64, opts forgejo_sdk.MergePullRequestOption) (bool, error) {
	return false, nil
}
func (m *mockForgejoService) ListPRCommits(owner, repo string, index int64, opts forgejo_sdk.ListPullRequestCommitsOptions) ([]*models.Commit, error) {
	return nil, nil
}
func (m *mockForgejoService) ListPRFiles(owner, repo string, index int64, opts forgejo_sdk.ListPullRequestFilesOptions) ([]*models.ChangedFile, error) {
	return nil, nil
}
func (m *mockForgejoService) ListPRReviews(owner, repo string, index int64, opts forgejo_sdk.ListPullReviewsOptions) ([]*models.PullReview, error) {
	return nil, nil
}
func (m *mockForgejoService) GetPRDetailed(owner, repo string, index int64, includeCommits, includeFiles, includeComments, includeReviews bool) (*shared.PRDetailed, error) {
	if m.getPRDetailed != nil {
		return m.getPRDetailed(owner, repo, index, includeCommits, includeFiles, includeComments, includeReviews)
	}
	return &shared.PRDetailed{
		PullRequest: &models.PullRequest{
			Index:     index,
			Title:     "Test PR",
			State:     models.StateType("open"),
			Mergeable: true,
			HasMerged: false,
			User:      &models.User{UserName: "testuser"},
			Head:      &models.PRBranchInfo{Ref: "feature-branch"},
			Base:      &models.PRBranchInfo{Ref: "main"},
			Body:      "Test body",
		},
	}, nil
}
func (m *mockForgejoService) GetReviewSummary(owner, repo string, index int64) (*shared.ReviewSummary, error) {
	if m.getReviewSummary != nil {
		return m.getReviewSummary(owner, repo, index)
	}
	return &shared.ReviewSummary{
		Total:        2,
		Approved:     1,
		Pending:      1,
		OverallState: "pending",
	}, nil
}
func (m *mockForgejoService) GetRepo(owner, repo string) (*models.Repository, error) {
	return nil, nil
}
func (m *mockForgejoService) ListRepos(opts forgejo_sdk.ListReposOptions) ([]*models.Repository, error) {
	return nil, nil
}
func (m *mockForgejoService) CreateRepo(opts forgejo_sdk.CreateRepoOption) (*models.Repository, error) {
	return nil, nil
}
func (m *mockForgejoService) ListRepoLabels(owner, repo string, opts forgejo_sdk.ListLabelsOptions) ([]*models.Label, error) {
	return nil, nil
}
func (m *mockForgejoService) ListBranches(owner, repo string, opts forgejo_sdk.ListRepoBranchesOptions) ([]*models.Branch, error) {
	return nil, nil
}
func (m *mockForgejoService) CreateBranch(owner, repo string, opts forgejo_sdk.CreateBranchOption) (*models.Branch, error) {
	return nil, nil
}
func (m *mockForgejoService) DeleteBranch(owner, repo string, branch string) error {
	return nil
}
func (m *mockForgejoService) GetMyUserInfo() (*models.User, error) {
	return nil, nil
}

// Ensure mockForgejoService implements ForgejoService
var _ shared.ForgejoService = (*mockForgejoService)(nil)

func TestPrintPRView(t *testing.T) {
	tests := []struct {
		name            string
		includeCommits  bool
		includeFiles    bool
		includeComments bool
		reviewSummary   bool
	}{
		{
			name: "basic view without extras",
		},
		{
			name:           "view with commits",
			includeCommits: true,
		},
		{
			name:         "view with files",
			includeFiles: true,
		},
		{
			name:            "view with comments",
			includeComments: true,
		},
		{
			name:          "review summary",
			reviewSummary: true,
		},
		{
			name:            "all combined",
			includeCommits:  true,
			includeFiles:    true,
			includeComments: true,
			reviewSummary:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := &mockForgejoService{}
			mockOutput := &mockOutputService{}

			err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, tt.includeCommits, tt.includeFiles, tt.includeComments, tt.reviewSummary)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestPrintPRViewWithCommits(t *testing.T) {
	mockSvc := &mockForgejoService{
		getPRDetailed: func(owner, repo string, index int64, includeCommits, includeFiles, includeComments, includeReviews bool) (*shared.PRDetailed, error) {
			return &shared.PRDetailed{
				PullRequest: &models.PullRequest{
					Index:     index,
					Title:     "Test PR",
					State:     models.StateType("open"),
					Mergeable: true,
					HasMerged: false,
					User:      &models.User{UserName: "testuser"},
					Head:      &models.PRBranchInfo{Ref: "feature-branch"},
					Base:      &models.PRBranchInfo{Ref: "main"},
					Body:      "Test body",
				},
				Commits: []*models.Commit{
					{SHA: "abc123"},
				},
			}, nil
		},
	}
	mockOutput := &mockOutputService{}

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, true, false, false, false)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestPrintPRViewWithReviewSummary(t *testing.T) {
	mockSvc := &mockForgejoService{
		getReviewSummary: func(owner, repo string, index int64) (*shared.ReviewSummary, error) {
			return &shared.ReviewSummary{
				Total:        3,
				Approved:     2,
				Pending:      1,
				OverallState: "pending",
			}, nil
		},
	}
	mockOutput := &mockOutputService{}

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, false, false, true)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestPrintPRViewWithFiles(t *testing.T) {
	mockSvc := &mockForgejoService{
		getPRDetailed: func(owner, repo string, index int64, includeCommits, includeFiles, includeComments, includeReviews bool) (*shared.PRDetailed, error) {
			return &shared.PRDetailed{
				PullRequest: &models.PullRequest{
					Index:     index,
					Title:     "Test PR",
					State:     models.StateType("open"),
					Mergeable: true,
					HasMerged: false,
					User:      &models.User{UserName: "testuser"},
					Head:      &models.PRBranchInfo{Ref: "feature-branch"},
					Base:      &models.PRBranchInfo{Ref: "main"},
					Body:      "Test body",
				},
				Files: []*models.ChangedFile{
					{Filename: "main.go"},
				},
			}, nil
		},
	}
	mockOutput := &mockOutputService{}

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, true, false, false)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestPrintPRViewWithComments(t *testing.T) {
	mockSvc := &mockForgejoService{
		getPRDetailed: func(owner, repo string, index int64, includeCommits, includeFiles, includeComments, includeReviews bool) (*shared.PRDetailed, error) {
			return &shared.PRDetailed{
				PullRequest: &models.PullRequest{
					Index:     index,
					Title:     "Test PR",
					State:     models.StateType("open"),
					Mergeable: true,
					HasMerged: false,
					User:      &models.User{UserName: "testuser"},
					Head:      &models.PRBranchInfo{Ref: "feature-branch"},
					Base:      &models.PRBranchInfo{Ref: "main"},
					Body:      "Test body",
				},
				Comments: []*models.Comment{
					{ID: 1, Body: "LGTM"},
				},
			}, nil
		},
	}
	mockOutput := &mockOutputService{}

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, false, true, false)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestPrintPRViewWithReviews(t *testing.T) {
	mockSvc := &mockForgejoService{
		getPRDetailed: func(owner, repo string, index int64, includeCommits, includeFiles, includeComments, includeReviews bool) (*shared.PRDetailed, error) {
			return &shared.PRDetailed{
				PullRequest: &models.PullRequest{
					Index:     index,
					Title:     "Test PR",
					State:     models.StateType("open"),
					Mergeable: true,
					HasMerged: false,
					User:      &models.User{UserName: "testuser"},
					Head:      &models.PRBranchInfo{Ref: "feature-branch"},
					Base:      &models.PRBranchInfo{Ref: "main"},
					Body:      "Test body",
				},
				Reviews: []*models.PullReview{
					{ID: 1, State: models.ReviewStateType("APPROVED")},
				},
			}, nil
		},
		getReviewSummary: func(owner, repo string, index int64) (*shared.ReviewSummary, error) {
			return &shared.ReviewSummary{
				Total:        1,
				Approved:     1,
				OverallState: "approved",
			}, nil
		},
	}
	mockOutput := &mockOutputService{}

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, false, false, true)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestPrintPRViewGetPRDetailedError(t *testing.T) {
	testErr := errors.New("API error")
	mockSvc := &mockForgejoService{
		getPRDetailed: func(owner, repo string, index int64, includeCommits, includeFiles, includeComments, includeReviews bool) (*shared.PRDetailed, error) {
			return nil, testErr
		},
	}
	mockOutput := &mockOutputService{}

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, false, false, false)
	if err == nil {
		t.Error("expected error but got nil")
	}
}

func TestPrintPRViewEmptyCollections(t *testing.T) {
	mockSvc := &mockForgejoService{
		getPRDetailed: func(owner, repo string, index int64, includeCommits, includeFiles, includeComments, includeReviews bool) (*shared.PRDetailed, error) {
			return &shared.PRDetailed{
				PullRequest: &models.PullRequest{
					Index:     index,
					Title:     "Test PR",
					State:     models.StateType("open"),
					Mergeable: true,
					HasMerged: false,
					User:      &models.User{UserName: "testuser"},
					Head:      &models.PRBranchInfo{Ref: "feature-branch"},
					Base:      &models.PRBranchInfo{Ref: "main"},
					Body:      "Test body",
				},
				// Empty collections - should not be included in output
				Commits:  []*models.Commit{},
				Files:    []*models.ChangedFile{},
				Comments: []*models.Comment{},
				Reviews:  []*models.PullReview{},
			}, nil
		},
	}
	mockOutput := &mockOutputService{}

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, true, true, true, false)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestPrintPRViewNoReviewsWhenSummaryRequestedButNoReviewsData(t *testing.T) {
	mockSvc := &mockForgejoService{
		getPRDetailed: func(owner, repo string, index int64, includeCommits, includeFiles, includeComments, includeReviews bool) (*shared.PRDetailed, error) {
			return &shared.PRDetailed{
				PullRequest: &models.PullRequest{
					Index:     index,
					Title:     "Test PR",
					State:     models.StateType("open"),
					Mergeable: true,
					HasMerged: false,
					User:      &models.User{UserName: "testuser"},
					Head:      &models.PRBranchInfo{Ref: "feature-branch"},
					Base:      &models.PRBranchInfo{Ref: "main"},
					Body:      "Test body",
				},
				Reviews: nil, // No reviews data
			}, nil
		},
	}
	mockOutput := &mockOutputService{}

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, false, false, true)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestFilterPRsByLabelsNilList(t *testing.T) {
	result := filterPRsByLabels(nil, "", "")
	if result != nil {
		t.Errorf("expected nil, got %v", result)
	}
}

func TestFilterPRsByMergeableNilList(t *testing.T) {
	result := filterPRsByMergeable(nil)
	if result != nil {
		t.Errorf("expected nil, got %v", result)
	}
}
