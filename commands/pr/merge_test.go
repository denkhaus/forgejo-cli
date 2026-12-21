package pr

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	forgejo_sdk "github.com/denkhaus/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// StateType is an alias to match the models.StateType
type StateType = models.StateType

func TestMergeCmdCommentFileFlag(t *testing.T) {
	names := map[string]bool{}
	for _, f := range MergeCmd().Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	require.True(t, names["comment"], "merge: --comment flag must be registered")
	require.True(t, names["comment-file"], "merge: --comment-file flag must be registered")
}

func TestValidatePRForMerge(t *testing.T) {
	tests := []struct {
		name           string
		pr             *models.PullRequest
		expectError    bool
		expectPrint    bool // whether Print should be called (for warnings)
		expectPrintErr bool // whether PrintError should be called
	}{
		{
			name:           "valid open and mergeable PR",
			pr:             &models.PullRequest{Index: 1, State: StateType(constants.StateOpen), Mergeable: true, HasMerged: false},
			expectError:    false,
			expectPrint:    false,
			expectPrintErr: false,
		},
		{
			name:           "closed PR should fail",
			pr:             &models.PullRequest{Index: 2, State: StateType(constants.StateClosed), Mergeable: true, HasMerged: false},
			expectError:    true,
			expectPrint:    false,
			expectPrintErr: true,
		},
		{
			name:           "already merged PR should fail",
			pr:             &models.PullRequest{Index: 3, State: StateType(constants.StateOpen), Mergeable: true, HasMerged: true},
			expectError:    true,
			expectPrint:    false,
			expectPrintErr: true,
		},
		{
			name:           "PR with merge conflicts should fail",
			pr:             &models.PullRequest{Index: 4, State: StateType(constants.StateOpen), Mergeable: false, HasMerged: false},
			expectError:    true,
			expectPrint:    true, // warning about merge conflicts (multiple prints)
			expectPrintErr: true,
		},
		{
			name:           "closed and merged PR should fail",
			pr:             &models.PullRequest{Index: 5, State: StateType(constants.StateClosed), Mergeable: true, HasMerged: true},
			expectError:    true,
			expectPrint:    false,
			expectPrintErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockOutput := mocks.NewMockOutputService(ctrl)

			// Set up expectations based on test case
			if tt.expectPrint {
				mockOutput.EXPECT().Print(gomock.Any()).Return(nil).AnyTimes()
			}
			if tt.expectPrintErr {
				mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)
			}

			err := validatePRForMerge(tt.pr, mockOutput)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestDoMerge(t *testing.T) {
	tests := []struct {
		name         string
		comment      string
		squash       bool
		rebase       bool
		commitMsg    string
		deleteBranch bool
		force        bool
		setupMock    func(*mocks.MockForgejoService, *models.PullRequest)
		expectError  bool
	}{
		{
			name:         "merge PR successfully",
			comment:      "",
			squash:       false,
			rebase:       false,
			commitMsg:    "",
			deleteBranch: false,
			force:        true,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(pr, nil)
				m.EXPECT().MergePullRequest("owner", "repo", int64(42), gomock.Any()).Return(true, nil)
			},
			expectError: false,
		},
		{
			name:         "merge with squash",
			comment:      "",
			squash:       true,
			rebase:       false,
			commitMsg:    "",
			deleteBranch: false,
			force:        true,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(pr, nil)
				m.EXPECT().MergePullRequest("owner", "repo", int64(42), gomock.Any()).
					DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.MergePullRequestOption) (bool, error) {
						require.Equal(t, forgejo_sdk.MergeStyleSquash, opts.Style)
						return true, nil
					})
			},
			expectError: false,
		},
		{
			name:         "merge with rebase",
			comment:      "",
			squash:       false,
			rebase:       true,
			commitMsg:    "",
			deleteBranch: false,
			force:        true,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(pr, nil)
				m.EXPECT().MergePullRequest("owner", "repo", int64(42), gomock.Any()).
					DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.MergePullRequestOption) (bool, error) {
						require.Equal(t, forgejo_sdk.MergeStyleRebase, opts.Style)
						return true, nil
					})
			},
			expectError: false,
		},
		{
			name:         "merge with custom commit message",
			comment:      "",
			squash:       false,
			rebase:       false,
			commitMsg:    "Custom message",
			deleteBranch: false,
			force:        true,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(pr, nil)
				m.EXPECT().MergePullRequest("owner", "repo", int64(42), gomock.Any()).
					DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.MergePullRequestOption) (bool, error) {
						require.Equal(t, "Custom message", opts.Message)
						return true, nil
					})
			},
			expectError: false,
		},
		{
			name:         "merge with comment",
			comment:      "Merging this",
			squash:       false,
			rebase:       false,
			commitMsg:    "",
			deleteBranch: false,
			force:        true,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(pr, nil)
				m.EXPECT().CreateIssueComment("owner", "repo", int64(42), gomock.Any()).Return(&models.Comment{ID: 1}, nil)
				m.EXPECT().MergePullRequest("owner", "repo", int64(42), gomock.Any()).Return(true, nil)
			},
			expectError: false,
		},
		{
			name:         "merge with delete branch",
			comment:      "",
			squash:       false,
			rebase:       false,
			commitMsg:    "",
			deleteBranch: true,
			force:        true,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(pr, nil)
				m.EXPECT().MergePullRequest("owner", "repo", int64(42), gomock.Any()).Return(true, nil)
				m.EXPECT().DeleteBranch("owner", "repo", "feature-branch").Return(nil)
			},
			expectError: false,
		},
		{
			name:         "merge fails",
			comment:      "",
			squash:       false,
			rebase:       false,
			commitMsg:    "",
			deleteBranch: false,
			force:        true,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(pr, nil)
				m.EXPECT().MergePullRequest("owner", "repo", int64(42), gomock.Any()).Return(false, errors.New("merge failed"))
			},
			expectError: true,
		},
		{
			name:         "server rejects merge persistently (branch protection)",
			comment:      "",
			squash:       false,
			rebase:       false,
			commitMsg:    "",
			deleteBranch: true,
			force:        true,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				// (false, nil) = non-200 verdict, no error — e.g. unmet
				// branch protection. The verification loop re-reads the
				// PR after every attempt; it stays unmerged.
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(pr, nil).Times(mergeRetryAttempts + 1)
				m.EXPECT().MergePullRequest("owner", "repo", int64(42), gomock.Any()).Return(false, nil).Times(mergeRetryAttempts)
				// DeleteBranch must NOT be called for a rejected merge.
			},
			expectError: true,
		},
		{
			name:         "non-200 verdict but server merged the PR anyway",
			comment:      "",
			squash:       false,
			rebase:       false,
			commitMsg:    "",
			deleteBranch: true,
			force:        true,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(pr, nil)
				m.EXPECT().MergePullRequest("owner", "repo", int64(42), gomock.Any()).Return(false, nil)
				mergedPR := &models.PullRequest{
					Index:     42,
					State:     StateType(constants.StateClosed),
					Mergeable: true,
					HasMerged: true,
					Head:      &models.PRBranchInfo{Ref: "feature-branch"},
				}
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(mergedPR, nil)
				m.EXPECT().DeleteBranch("owner", "repo", "feature-branch").Return(nil)
			},
			expectError: false,
		},
		{
			name:         "transient non-200 verdict, retry succeeds",
			comment:      "",
			squash:       false,
			rebase:       false,
			commitMsg:    "",
			deleteBranch: false,
			force:        true,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(pr, nil)
				// First attempt: mergeability still computing (405).
				m.EXPECT().MergePullRequest("owner", "repo", int64(42), gomock.Any()).Return(false, nil)
				// Verification: still unmerged.
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(pr, nil)
				// Second attempt: the check completed, merge goes through.
				m.EXPECT().MergePullRequest("owner", "repo", int64(42), gomock.Any()).Return(true, nil)
			},
			expectError: false,
		},
		{
			name:         "get PR fails",
			comment:      "",
			squash:       false,
			rebase:       false,
			commitMsg:    "",
			deleteBranch: false,
			force:        true,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(nil, errors.New("PR not found"))
			},
			expectError: true,
		},
		{
			name:         "comment fails but merge continues with warning",
			comment:      "Will fail",
			squash:       false,
			rebase:       false,
			commitMsg:    "",
			deleteBranch: false,
			force:        true,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(pr, nil)
				m.EXPECT().CreateIssueComment("owner", "repo", int64(42), gomock.Any()).Return(nil, errors.New("comment failed"))
				m.EXPECT().MergePullRequest("owner", "repo", int64(42), gomock.Any()).Return(true, nil)
			},
			expectError: false,
		},
		{
			name:         "delete branch fails but merge succeeds with warning",
			comment:      "",
			squash:       false,
			rebase:       false,
			commitMsg:    "",
			deleteBranch: true,
			force:        true,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(pr, nil)
				m.EXPECT().MergePullRequest("owner", "repo", int64(42), gomock.Any()).Return(true, nil)
				m.EXPECT().DeleteBranch("owner", "repo", "feature-branch").Return(errors.New("branch not found"))
			},
			expectError: false,
		},
		{
			name:         "validation fails without force",
			comment:      "",
			squash:       false,
			rebase:       false,
			commitMsg:    "",
			deleteBranch: false,
			force:        false,
			setupMock: func(m *mocks.MockForgejoService, pr *models.PullRequest) {
				prWithConflicts := &models.PullRequest{
					Index:     42,
					State:     StateType(constants.StateOpen),
					Mergeable: false,
					HasMerged: false,
				}
				m.EXPECT().GetPullRequest("owner", "repo", int64(42)).Return(prWithConflicts, nil)
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockSvc := mocks.NewMockForgejoService(ctrl)
			mockOutput := mocks.NewMockOutputService(ctrl)

			testPR := &models.PullRequest{
				Index:     42,
				State:     StateType(constants.StateOpen),
				Mergeable: true,
				HasMerged: false,
				Head:      &models.PRBranchInfo{Ref: "feature-branch"},
			}

			tt.setupMock(mockSvc, testPR)

			if tt.expectError {
				mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)
				// Validation failure also prints warnings
				if tt.name == "validation fails without force" {
					mockOutput.EXPECT().Print(gomock.Any()).Return(nil).Times(2)
				}
			} else {
				// Successful merge always calls PrintSuccess
				mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)
				// Additional Print calls for delete branch
				if tt.deleteBranch && tt.name != "delete branch fails but merge succeeds with warning" {
					mockOutput.EXPECT().Print(gomock.Any()).Return(nil)
				}
				// Print calls for warnings (comment/delete failures)
				if tt.name == "comment fails but merge continues with warning" || tt.name == "delete branch fails but merge succeeds with warning" {
					mockOutput.EXPECT().Print(gomock.Any()).Return(nil)
				}
			}

			err := doMerge(mockOutput, mockSvc, "owner", "repo", 42, tt.comment, tt.squash, tt.rebase, tt.commitMsg, tt.deleteBranch, tt.force)
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestParseReviewIDArg(t *testing.T) {
	// This is tested via the review package's parseReviewIDArg function
	// which is shared across review commands
}
