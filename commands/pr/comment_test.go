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

// TestCommentCmd verifies the comment command definition.
func TestCommentCmd(t *testing.T) {
	cmd := CommentCmd()
	require.Equal(t, "comment", cmd.Name)
	require.Equal(t, "<pr-number>", cmd.ArgsUsage)

	flagNames := make(map[string]bool)
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			flagNames[n] = true
		}
	}
	require.True(t, flagNames["repo"])
	require.True(t, flagNames["body"])
	require.True(t, flagNames["body-file"], "--body-file flag must be registered")
}

func TestDoComment(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		setupMock   func(*mocks.MockForgejoService)
		expectError bool
	}{
		{
			name: "add comment successfully",
			body: "Looks good to me",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					CreateIssueComment("owner", "repo", int64(42), forgejo_sdk.CreateIssueCommentOption{Body: "Looks good to me"}).
					Return(&models.Comment{ID: 123, Body: "Looks good to me"}, nil)
			},
			expectError: false,
		},
		{
			name: "comment creation fails",
			body: "Fail",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					CreateIssueComment("owner", "repo", int64(42), forgejo_sdk.CreateIssueCommentOption{Body: "Fail"}).
					Return(nil, errors.New("API error"))
			},
			expectError: true,
		},
		{
			name: "empty comment body",
			body: "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().
					CreateIssueComment("owner", "repo", int64(42), forgejo_sdk.CreateIssueCommentOption{Body: ""}).
					Return(&models.Comment{ID: 124, Body: ""}, nil)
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

			err := doComment(mockOutput, mockSvc, "owner", "repo", 42, tt.body)
			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
