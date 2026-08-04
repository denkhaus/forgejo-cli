package pr

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// TestCloseCmd verifies the close command definition.
func TestCloseCmd(t *testing.T) {
	cmd := CloseCmd()
	require.Equal(t, "close", cmd.Name)
	require.Equal(t, []string{"c"}, cmd.Aliases)
	require.Equal(t, "<pr-number>", cmd.ArgsUsage)

	flagNames := make(map[string]bool)
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			flagNames[n] = true
		}
	}
	require.True(t, flagNames["repo"])
	require.True(t, flagNames["comment"])
	require.True(t, flagNames["comment-file"], "--comment-file flag must be registered")
}

func TestDoClose(t *testing.T) {
	tests := []struct {
		name        string
		comment     string
		setupMock   func(*mocks.MockForgejoService)
		expectError bool
	}{
		{
			name:    "close PR successfully",
			comment: "",
			setupMock: func(m *mocks.MockForgejoService) {
				state := forgejo_sdk.StateClosed
				m.EXPECT().
					UpdatePullRequest("owner", "repo", int64(42), forgejo_sdk.EditPullRequestOption{State: &state}).
					Return(&models.PullRequest{Index: 42, Title: "Fix bug", State: StateType(forgejo_sdk.StateClosed)}, nil)
			},
			expectError: false,
		},
		{
			name:    "close PR with comment",
			comment: "Closing this",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					CreateIssueComment("owner", "repo", int64(42), forgejo_sdk.CreateIssueCommentOption{Body: "Closing this"}).
					Return(&models.Comment{ID: 1, Body: "Closing this"}, nil)
				state := forgejo_sdk.StateClosed
				m.EXPECT().
					UpdatePullRequest("owner", "repo", int64(42), forgejo_sdk.EditPullRequestOption{State: &state}).
					Return(&models.PullRequest{Index: 42, Title: "Fix bug", State: StateType(forgejo_sdk.StateClosed)}, nil)
			},
			expectError: false,
		},
		{
			name:    "comment creation fails",
			comment: "Fail here",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					CreateIssueComment("owner", "repo", int64(42), forgejo_sdk.CreateIssueCommentOption{Body: "Fail here"}).
					Return(nil, errors.New("comment failed"))
			},
			expectError: true,
		},
		{
			name:    "update fails",
			comment: "",
			setupMock: func(m *mocks.MockForgejoService) {
				state := forgejo_sdk.StateClosed
				m.EXPECT().
					UpdatePullRequest("owner", "repo", int64(42), forgejo_sdk.EditPullRequestOption{State: &state}).
					Return(nil, errors.New("update failed"))
			},
			expectError: true,
		},
		{
			name:    "close PR with empty comment is ignored",
			comment: "",
			setupMock: func(m *mocks.MockForgejoService) {
				state := forgejo_sdk.StateClosed
				m.EXPECT().
					UpdatePullRequest("owner", "repo", int64(42), forgejo_sdk.EditPullRequestOption{State: &state}).
					Return(&models.PullRequest{Index: 42, Title: "Fix bug", State: StateType(forgejo_sdk.StateClosed)}, nil)
			},
			expectError: false,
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
				mockOutput.EXPECT().Print(gomock.Any()).Return(nil)
			}

			err := doClose(mockOutput, mockSvc, "owner", "repo", 42, tt.comment)
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
