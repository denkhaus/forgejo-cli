package pr

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// defaultPRDetailed builds a PR detailed response fixture for printPRView tests.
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

// defaultReviewSummary builds a review summary fixture.
func defaultReviewSummary() *shared.ReviewSummary {
	return &shared.ReviewSummary{
		Total:        2,
		Approved:     1,
		Pending:      1,
		OverallState: "pending",
	}
}

// newOutputMock creates a generated OutputService mock that expects a single
// PrintPRView call (the terminal call of printPRView on the success path).
func newOutputMock(ctrl *gomock.Controller) *mocks.MockOutputService {
	mockOutput := mocks.NewMockOutputService(ctrl)
	mockOutput.EXPECT().PrintPRView(gomock.Any()).Return(nil)
	return mockOutput
}

// setupPrintPRViewExpectations wires the forgejo service expectations for a view.
func setupPrintPRViewExpectations(mockSvc *mocks.MockForgejoService, owner, repo string, index int64, includeCommits, includeFiles, includeComments, reviewSummary bool) {
	mockSvc.EXPECT().
		GetPRDetailed(owner, repo, index, includeCommits, includeFiles, includeComments, false).
		Return(defaultPRDetailed(index), nil)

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
		{name: "basic view without extras"},
		{name: "view with commits", includeCommits: true},
		{name: "view with files", includeFiles: true},
		{name: "view with comments", includeComments: true},
		{name: "review summary", reviewSummary: true},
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
			mockOutput := newOutputMock(ctrl)

			setupPrintPRViewExpectations(mockSvc, "owner", "repo", 1, tt.includeCommits, tt.includeFiles, tt.includeComments, tt.reviewSummary)

			err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, tt.includeCommits, tt.includeFiles, tt.includeComments, tt.reviewSummary)
			require.NoError(t, err)
		})
	}
}

func TestPrintPRViewWithCommits(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := newOutputMock(ctrl)

	expectedPR := &shared.PRDetailed{
		PullRequest: &models.PullRequest{
			Index: 1, Title: "Test PR", State: models.StateType("open"),
			Mergeable: true, HasMerged: false,
			User: &models.User{UserName: "testuser"},
			Head: &models.PRBranchInfo{Ref: "feature-branch"},
			Base: &models.PRBranchInfo{Ref: "main"},
			Body: "Test body",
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
	mockOutput := newOutputMock(ctrl)

	mockSvc.EXPECT().
		GetPRDetailed("owner", "repo", int64(1), false, false, false, false).
		Return(defaultPRDetailed(1), nil)
	mockSvc.EXPECT().
		GetReviewSummary("owner", "repo", int64(1)).
		Return(&shared.ReviewSummary{Total: 3, Approved: 2, Pending: 1, OverallState: "approved"}, nil)

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, false, false, true)
	require.NoError(t, err)
}

func TestPrintPRViewWithFiles(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := newOutputMock(ctrl)

	expectedPR := defaultPRDetailed(1)
	expectedPR.Files = []*models.ChangedFile{{Filename: "main.go"}}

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
	mockOutput := newOutputMock(ctrl)

	expectedPR := defaultPRDetailed(1)
	expectedPR.Comments = []*models.Comment{
		{ID: 1, Body: "First comment"},
		{ID: 2, Body: "Second comment"},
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
	mockOutput := newOutputMock(ctrl)

	mockSvc.EXPECT().
		GetPRDetailed("owner", "repo", int64(1), false, false, false, false).
		Return(defaultPRDetailed(1), nil)
	mockSvc.EXPECT().
		GetReviewSummary("owner", "repo", int64(1)).
		Return(&shared.ReviewSummary{Total: 2, Approved: 1, Pending: 1, OverallState: "pending"}, nil)

	err := printPRView(mockOutput, mockSvc, "owner", "repo", 1, false, false, false, true)
	require.NoError(t, err)
}

func TestPrintPRViewGetPRDetailedError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := mocks.NewMockOutputService(ctrl)
	mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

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
	mockOutput := newOutputMock(ctrl)

	expectedPR := defaultPRDetailed(1)
	expectedPR.Commits = []*models.Commit{}
	expectedPR.Files = []*models.ChangedFile{}
	expectedPR.Comments = []*models.Comment{}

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
	mockOutput := newOutputMock(ctrl)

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
