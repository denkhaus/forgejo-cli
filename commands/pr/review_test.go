package pr

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestReviewCmd(t *testing.T) {
	cmd := ReviewCmd()
	assert.Equal(t, "review", cmd.Name)
	assert.Len(t, cmd.Commands, 5)
}

func TestParseReviewState(t *testing.T) {
	tests := []struct {
		event string
		want  forgejo_sdk.ReviewStateType
		ok    bool
	}{
		{"approve", forgejo_sdk.ReviewStateApproved, true},
		{"approved", forgejo_sdk.ReviewStateApproved, true},
		{"APPROVED", forgejo_sdk.ReviewStateApproved, true},
		{"request-changes", forgejo_sdk.ReviewStateRequestChanges, true},
		{"request_changes", forgejo_sdk.ReviewStateRequestChanges, true},
		{"REQUEST_CHANGES", forgejo_sdk.ReviewStateRequestChanges, true},
		{"comment", forgejo_sdk.ReviewStateComment, true},
		{"COMMENT", forgejo_sdk.ReviewStateComment, true},
		{"bogus", "", false},
	}
	for _, tt := range tests {
		got, err := parseReviewState(tt.event)
		if tt.ok {
			assert.NoError(t, err, tt.event)
			assert.Equal(t, tt.want, got, tt.event)
		} else {
			assert.Error(t, err, tt.event)
		}
	}
}

func TestDoCreateReview(t *testing.T) {
	tests := []struct {
		name        string
		event       string
		body        string
		setupMock   func(*mocks.MockForgejoService)
		expectError bool
	}{
		{
			name:  "create approve review",
			event: "approve",
			body:  "Looks good",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					CreatePullReview("owner", "repo", int64(42), gomock.Any()).
					DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.CreatePullReviewOptions) (*models.PullReview, error) {
						require.Equal(t, forgejo_sdk.ReviewStateApproved, opts.State)
						require.Equal(t, "Looks good", opts.Body)
						return &models.PullReview{ID: 1, State: "approved"}, nil
					})
			},
			expectError: false,
		},
		{
			name:  "create request-changes review",
			event: "request-changes",
			body:  "Please fix",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					CreatePullReview("owner", "repo", int64(42), gomock.Any()).
					DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.CreatePullReviewOptions) (*models.PullReview, error) {
						require.Equal(t, forgejo_sdk.ReviewStateRequestChanges, opts.State)
						return &models.PullReview{ID: 2, State: "request_changes"}, nil
					})
			},
			expectError: false,
		},
		{
			name:  "create comment review",
			event: "comment",
			body:  "Some feedback",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					CreatePullReview("owner", "repo", int64(42), gomock.Any()).
					DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.CreatePullReviewOptions) (*models.PullReview, error) {
						require.Equal(t, forgejo_sdk.ReviewStateComment, opts.State)
						return &models.PullReview{ID: 3, State: "comment"}, nil
					})
			},
			expectError: false,
		},
		{
			name:        "invalid review state",
			event:       "invalid",
			body:        "Won't work",
			setupMock:   func(m *mocks.MockForgejoService) {},
			expectError: true,
		},
		{
			name:  "API error",
			event: "approve",
			body:  "Will fail",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					CreatePullReview("owner", "repo", int64(42), gomock.Any()).
					Return(nil, errors.New("API error"))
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

			tt.setupMock(mockSvc)

			if tt.expectError {
				if tt.event != "invalid" {
					mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)
				}
			} else {
				mockOutput.EXPECT().Print(gomock.Any()).Return(nil)
			}

			err := doCreateReview(mockOutput, mockSvc, "owner", "repo", 42, tt.event, tt.body)
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoReviewRequest(t *testing.T) {
	tests := []struct {
		name        string
		reviewers   string
		remove      bool
		setupMock   func(*mocks.MockForgejoService)
		expectError bool
	}{
		{
			name:      "request reviewers",
			reviewers: "user1,user2",
			remove:    false,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					CreateReviewRequests("owner", "repo", int64(42), gomock.Any()).
					Return(nil)
			},
			expectError: false,
		},
		{
			name:      "remove reviewers",
			reviewers: "user1",
			remove:    true,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					DeleteReviewRequests("owner", "repo", int64(42), gomock.Any()).
					Return(nil)
			},
			expectError: false,
		},
		{
			name:      "request reviewers fails",
			reviewers: "user1",
			remove:    false,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					CreateReviewRequests("owner", "repo", int64(42), gomock.Any()).
					Return(errors.New("API error"))
			},
			expectError: true,
		},
		{
			name:      "remove reviewers fails",
			reviewers: "user1",
			remove:    true,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					DeleteReviewRequests("owner", "repo", int64(42), gomock.Any()).
					Return(errors.New("API error"))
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

			tt.setupMock(mockSvc)

			if tt.expectError {
				mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)
			} else {
				mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)
			}

			err := doReviewRequest(mockOutput, mockSvc, "owner", "repo", 42, tt.reviewers, tt.remove)
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoDismissReview(t *testing.T) {
	tests := []struct {
		name        string
		message     string
		setupMock   func(*mocks.MockForgejoService)
		expectError bool
	}{
		{
			name:    "dismiss review with message",
			message: "Dismissed for inactivity",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					DismissPullReview("owner", "repo", int64(42), int64(123), gomock.Any()).
					DoAndReturn(func(_, _ string, _, _ int64, opts models.DismissPullReviewOptions) error {
						require.Equal(t, "Dismissed for inactivity", opts.Message)
						return nil
					})
			},
			expectError: false,
		},
		{
			name:    "dismiss review without message",
			message: "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					DismissPullReview("owner", "repo", int64(42), int64(123), gomock.Any()).
					Return(nil)
			},
			expectError: false,
		},
		{
			name:    "dismiss fails",
			message: "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					DismissPullReview("owner", "repo", int64(42), int64(123), gomock.Any()).
					Return(errors.New("API error"))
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

			tt.setupMock(mockSvc)

			if tt.expectError {
				mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)
			} else {
				mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)
			}

			err := doDismissReview(mockOutput, mockSvc, "owner", "repo", 42, 123, tt.message)
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoUnDismissReview(t *testing.T) {
	tests := []struct {
		name        string
		setupMock   func(*mocks.MockForgejoService)
		expectError bool
	}{
		{
			name: "undismiss review successfully",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					UnDismissPullReview("owner", "repo", int64(42), int64(123)).
					Return(nil)
			},
			expectError: false,
		},
		{
			name: "undismiss fails",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					UnDismissPullReview("owner", "repo", int64(42), int64(123)).
					Return(errors.New("API error"))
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

			tt.setupMock(mockSvc)

			if tt.expectError {
				mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)
			} else {
				mockOutput.EXPECT().PrintSuccess(gomock.Any()).Return(nil)
			}

			err := doUnDismissReview(mockOutput, mockSvc, "owner", "repo", 42, 123)
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
