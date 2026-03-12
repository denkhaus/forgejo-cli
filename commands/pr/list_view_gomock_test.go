package pr

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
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

// Helper function to create default PR detailed response
func defaultPRDetailed(index int64) *shared.PRDetailed {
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
	}
}

// Helper function to create default review summary
func defaultReviewSummary() *shared.ReviewSummary {
	return &shared.ReviewSummary{
		Total:        2,
		Approved:     1,
		Pending:      1,
		OverallState: "pending",
	}
}

// Helper to setup common mock expectations for printPRView
func setupPrintPRViewExpectations(mockSvc *mocks.MockForgejoService, owner, repo string, index int64, includeCommits, includeFiles, includeComments, reviewSummary bool) {
	// GetPRDetailed is always called
	mockSvc.EXPECT().
		GetPRDetailed(owner, repo, index, includeCommits, includeFiles, includeComments, false).
		Return(defaultPRDetailed(index), nil)

	// GetReviewSummary is called only when reviewSummary is true
	if reviewSummary {
		mockSvc.EXPECT().
			GetReviewSummary(owner, repo, index).
			Return(defaultReviewSummary(), nil)
	}
}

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
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockSvc := mocks.NewMockForgejoService(ctrl)
			mockOutput := &mockOutputService{}

			setupPrintPRViewExpectations(mockSvc, "owner", "repo", 1, tt.includeCommits, tt.includeFiles, tt.includeComments, tt.reviewSummary)

			err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, tt.includeCommits, tt.includeFiles, tt.includeComments, tt.reviewSummary)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestPrintPRViewWithCommits(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := &mockOutputService{}

	expectedPR := &shared.PRDetailed{
		PullRequest: &models.PullRequest{
			Index:     1,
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
			{SHA: "abc123", Commit: &models.RepoCommit{Message: "Initial commit"}},
		},
	}

	mockSvc.EXPECT().
		GetPRDetailed("owner", "repo", int64(1), true, false, false, false).
		Return(expectedPR, nil)

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, true, false, false, false)
	require.NoError(t, err)
}

func TestPrintPRViewWithReviewSummary(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := &mockOutputService{}

	expectedSummary := &shared.ReviewSummary{
		Total:        3,
		Approved:     2,
		Pending:      1,
		OverallState: "approved",
	}

	mockSvc.EXPECT().
		GetPRDetailed("owner", "repo", int64(1), false, false, false, false).
		Return(defaultPRDetailed(1), nil)

	mockSvc.EXPECT().
		GetReviewSummary("owner", "repo", int64(1)).
		Return(expectedSummary, nil)

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, false, false, true)
	require.NoError(t, err)
}

func TestPrintPRViewWithFiles(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := &mockOutputService{}

	expectedPR := &shared.PRDetailed{
		PullRequest: &models.PullRequest{
			Index:     1,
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
	}

	mockSvc.EXPECT().
		GetPRDetailed("owner", "repo", int64(1), false, true, false, false).
		Return(expectedPR, nil)

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, true, false, false)
	require.NoError(t, err)
}

func TestPrintPRViewWithComments(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := &mockOutputService{}

	expectedPR := &shared.PRDetailed{
		PullRequest: &models.PullRequest{
			Index:     1,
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
			{ID: 1, Body: "First comment"},
			{ID: 2, Body: "Second comment"},
		},
	}

	mockSvc.EXPECT().
		GetPRDetailed("owner", "repo", int64(1), false, false, true, false).
		Return(expectedPR, nil)

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, false, true, false)
	require.NoError(t, err)
}

func TestPrintPRViewWithReviews(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := &mockOutputService{}

	expectedSummary := &shared.ReviewSummary{
		Total:            2,
		Approved:         1,
		ChangesRequested: 0,
		Pending:          1,
		OverallState:     "pending",
	}

	mockSvc.EXPECT().
		GetPRDetailed("owner", "repo", int64(1), false, false, false, false).
		Return(defaultPRDetailed(1), nil)

	mockSvc.EXPECT().
		GetReviewSummary("owner", "repo", int64(1)).
		Return(expectedSummary, nil)

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, false, false, true)
	require.NoError(t, err)
}

func TestPrintPRViewGetPRDetailedError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := &mockOutputService{}

	mockSvc.EXPECT().
		GetPRDetailed("owner", "repo", int64(1), false, false, false, false).
		Return(nil, errors.New("API error"))

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, false, false, false)
	require.Error(t, err)
}

func TestPrintPRViewEmptyCollections(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := &mockOutputService{}

	// Test with all flags true but collections are empty
	expectedPR := &shared.PRDetailed{
		PullRequest: &models.PullRequest{
			Index:     1,
			Title:     "Test PR",
			State:     models.StateType("open"),
			Mergeable: true,
			HasMerged: false,
			User:      &models.User{UserName: "testuser"},
			Head:      &models.PRBranchInfo{Ref: "feature-branch"},
			Base:      &models.PRBranchInfo{Ref: "main"},
			Body:      "Test body",
		},
		Commits:  []*models.Commit{},
		Files:    []*models.ChangedFile{},
		Comments: []*models.Comment{},
	}

	mockSvc.EXPECT().
		GetPRDetailed("owner", "repo", int64(1), true, true, true, false).
		Return(expectedPR, nil)

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, true, true, true, false)
	require.NoError(t, err)
}

func TestPrintPRViewNoReviewsWhenSummaryRequestedButNoReviewsData(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := &mockOutputService{}

	mockSvc.EXPECT().
		GetPRDetailed("owner", "repo", int64(1), false, false, false, false).
		Return(defaultPRDetailed(1), nil)

	mockSvc.EXPECT().
		GetReviewSummary("owner", "repo", int64(1)).
		Return(nil, errors.New("no reviews"))

	// Should not fail - GetReviewSummary errors are silently ignored
	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, false, false, true)
	require.NoError(t, err)
}

// mockOutputService implements output.OutputService for testing
type mockOutputService struct{}

func (m *mockOutputService) Print(_ any) error                                         { return nil }
func (m *mockOutputService) PrintError(_ error) error                                  { return nil }
func (m *mockOutputService) PrintSuccess(_ string) error                               { return nil }
func (m *mockOutputService) PrintIssues(_ []*models.Issue) error                       { return nil }
func (m *mockOutputService) PrintPullRequests(_ []*models.PullRequest) error            { return nil }
func (m *mockOutputService) SetFormat(_ output.Format)                                 {}
func (m *mockOutputService) GetFormat() output.Format                                  { return output.FormatJSON }
func (m *mockOutputService) SetFields(_ []string)                                      {}
func (m *mockOutputService) PrintIssuesWithFields(_ []shared.IssueListItem, _ []string) error {
	return nil
}
func (m *mockOutputService) PrintIssueView(_ shared.IssueViewResponse) error {
	return nil
}
func (m *mockOutputService) PrintPRView(_ shared.PRViewResponse) error {
	return nil
}

// Ensure mockOutputService implements OutputService
var _ output.OutputService = (*mockOutputService)(nil)
