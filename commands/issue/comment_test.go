package issue

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCommentCmd(t *testing.T) {
	cmd := CommentCmd()
	assert.Equal(t, "comment", cmd.Name)
	assert.Len(t, cmd.Commands, 2) // add + delete
}

func TestDoAddComment(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		setupMock   func(*mocks.MockForgejoService)
		setupOutput func(*mocks.MockOutputService)
		wantErr     bool
	}{
		{
			name: "add comment successfully",
			body: "Test comment",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					CreateIssueComment("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Comment{
						ID:   1,
						Body: "Test comment",
						User: &models.User{UserName: "testuser"},
					}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "create comment error",
			body: "Fail comment",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					CreateIssueComment("owner", "repo", int64(1), gomock.Any()).
					Return(nil, errors.New("create failed"))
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

			err := doAddComment(mockOut, mockSvc, "owner", "repo", 1, tt.body)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoDeleteComment(t *testing.T) {
	tests := []struct {
		name        string
		commentID   int64
		setupMock   func(*mocks.MockForgejoService)
		setupOutput func(*mocks.MockOutputService)
		wantErr     bool
	}{
		{
			name:      "delete comment successfully",
			commentID: 123,
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					DeleteIssueComment("owner", "repo", int64(123)).
					Return(nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().PrintSuccess("Deleted comment #123").Return(nil)
			},
			wantErr: false,
		},
		{
			name:      "delete comment error",
			commentID: 456,
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					DeleteIssueComment("owner", "repo", int64(456)).
					Return(errors.New("delete failed"))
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

			err := doDeleteComment(mockOut, mockSvc, "owner", "repo", tt.commentID)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestFormatCommentID(t *testing.T) {
	assert.Equal(t, "#1", formatCommentID(1))
	assert.Equal(t, "#123", formatCommentID(123))
	assert.Equal(t, "#9999", formatCommentID(9999))
}
