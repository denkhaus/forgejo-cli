package issue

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

func TestCloseCmd(t *testing.T) {
	cmd := CloseCmd()
	assert.Equal(t, "close", cmd.Name)
	assert.Contains(t, cmd.Aliases, "c")
	assert.Equal(t, "<issue-number>", cmd.ArgsUsage)
	assert.Len(t, cmd.Flags, 3) // repo + comment + comment-file

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["comment-file"], "--comment-file flag must be registered")
}

func TestDoClose(t *testing.T) {
	tests := []struct {
		name        string
		comment     string
		setupMock   func(*mocks.MockForgejoService)
		setupOutput func(*mocks.MockOutputService)
		wantErr     bool
	}{
		{
			name:    "close without comment",
			comment: "",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				state := forgejo_sdk.StateClosed
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), forgejo_sdk.EditIssueOption{State: &state}).
					Return(&models.Issue{
						Index: 1,
						Title: "Test Issue",
						State: models.StateType(forgejo_sdk.StateClosed),
					}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:    "close with comment",
			comment: "Closing this issue",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					CreateIssueComment("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Comment{ID: 1, Body: "Closing this issue"}, nil)
				state := forgejo_sdk.StateClosed
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), forgejo_sdk.EditIssueOption{State: &state}).
					Return(&models.Issue{
						Index: 1,
						Title: "Test Issue",
						State: models.StateType(forgejo_sdk.StateClosed),
					}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:    "comment creation error",
			comment: "Fail to comment",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					CreateIssueComment("owner", "repo", int64(1), gomock.Any()).
					Return(nil, errors.New("comment failed"))
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			},
			wantErr: true,
		},
		{
			name:    "update issue error",
			comment: "",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				state := forgejo_sdk.StateClosed
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), forgejo_sdk.EditIssueOption{State: &state}).
					Return(nil, errors.New("update failed"))
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockSvc := mocks.NewMockForgejoService(ctrl)
			mockOut := mocks.NewMockOutputService(ctrl)

			tt.setupMock(mockSvc)
			tt.setupOutput(mockOut)

			err := doClose(mockOut, mockSvc, "owner", "repo", 1, tt.comment)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
