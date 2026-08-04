package issue

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// TestCommentAddActionBodyFile is action-level coverage (review finding 4):
// it proves a --body-file's contents flow end-to-end through commentAddAction
// -> shared.ResolveContent -> doAddComment -> ForgejoService.CreateIssueComment.
// A fresh, mock-backed injector is scoped to this test via di.WithInjector, so
// the process-wide DI singleton is never mutated.
func TestCommentAddActionBodyFile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOut := mocks.NewMockOutputService(ctrl)

	inj := do.New()
	do.OverrideValue[shared.ForgejoService](inj, mockSvc)
	do.OverrideValue[output.OutputService](inj, mockOut)
	ctx := di.WithInjector(context.Background(), inj)

	tmp := filepath.Join(t.TempDir(), "comment.md")
	require.NoError(t, os.WriteFile(tmp, []byte("body from file"), 0o644))

	const want = "body from file"
	mockSvc.EXPECT().
		CreateIssueComment("owner", "repo", int64(1), gomock.Any()).
		DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.CreateIssueCommentOption) (*models.Comment, error) {
			assert.Equal(t, want, opts.Body, "--body-file content must reach CreateIssueComment")
			return &models.Comment{ID: 99, Body: want}, nil
		})
	mockOut.EXPECT().Print(gomock.Any()).Return(nil)

	cmd := commentAddCmd()
	require.NoError(t, cmd.Run(ctx, []string{"add", "1", "--repo", "owner/repo", "--body-file", tmp}))
}

func TestCommentCmd(t *testing.T) {
	cmd := CommentCmd()
	assert.Equal(t, "comment", cmd.Name)
	assert.Len(t, cmd.Commands, 3) // add + delete + list
	names := []string{cmd.Commands[0].Name, cmd.Commands[1].Name, cmd.Commands[2].Name}
	assert.Contains(t, names, "list")

	// The add subcommand registers --body and its --body-file companion
	// (ADR 0012); --body is no longer Required (body-file is an alternative).
	addFlags := map[string]bool{}
	for _, sub := range cmd.Commands {
		if sub.Name != "add" {
			continue
		}
		for _, f := range sub.Flags {
			for _, n := range f.Names() {
				addFlags[n] = true
			}
		}
	}
	assert.True(t, addFlags["body"], "comment add: --body flag must be registered")
	assert.True(t, addFlags["body-file"], "comment add: --body-file flag must be registered")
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

func TestDoListIssueComments(t *testing.T) {
	sampleComments := []*models.Comment{
		{ID: 10, Body: "first", User: &models.User{UserName: "alice"}},
		{ID: 11, Body: "second", User: &models.User{UserName: "bob"}},
	}
	fullPage := make([]*models.Comment, 50)
	for i := range fullPage {
		fullPage[i] = &models.Comment{ID: int64(100 + i), Body: "p"}
	}

	tests := []struct {
		name        string
		fetchAll    bool
		setupMock   func(*mocks.MockForgejoService)
		setupOutput func(*mocks.MockOutputService)
		wantErr     bool
	}{
		{
			name:     "list comments successfully",
			fetchAll: false,
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					ListIssueComments("owner", "repo", int64(1), gomock.Any()).
					Return(sampleComments, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().PrintIssueComments(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "list comments error",
			fetchAll: false,
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					ListIssueComments("owner", "repo", int64(1), gomock.Any()).
					Return(nil, errors.New("list failed"))
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			},
			wantErr: true,
		},
		{
			name:     "list all paginates until an empty page",
			fetchAll: true,
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				gomock.InOrder(
					mockSvc.EXPECT().
						ListIssueComments("owner", "repo", int64(1), gomock.Any()).
						Return(fullPage, nil),
					mockSvc.EXPECT().
						ListIssueComments("owner", "repo", int64(1), gomock.Any()).
						Return(nil, nil),
				)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().PrintIssueComments(gomock.Any()).Return(nil)
			},
			wantErr: false,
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

			err := doListIssueComments(mockOut, mockSvc, "owner", "repo", 1, 1, 5, tt.fetchAll)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
