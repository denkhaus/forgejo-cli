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

func TestUpdateCmd(t *testing.T) {
	cmd := UpdateCmd()
	assert.Equal(t, "update", cmd.Name)
	assert.Contains(t, cmd.Aliases, "edit")
	assert.Equal(t, "<issue-number>", cmd.ArgsUsage)
	assert.Len(t, cmd.Flags, 5) // repo + title + body + body-file + assignee

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["body-file"], "--body-file flag must be registered")
}

func TestDoUpdate(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		body        string
		bodySet     bool
		assignee    string
		setupMock   func(*mocks.MockForgejoService)
		setupOutput func(*mocks.MockOutputService)
		wantErr     bool
	}{
		{
			name:     "update title only",
			title:    "New Title",
			body:     "",
			assignee: "",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{Index: 1, Title: "New Title", State: "open"}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "update body only",
			title:    "",
			body:     "New body",
			bodySet:  true,
			assignee: "",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{Index: 1, Title: "Test", Body: "New body", State: "open"}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:    "clear body to empty",
			body:    "",
			bodySet: true,
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					DoAndReturn(func(_, _ string, _ int64, opts forgejo_sdk.EditIssueOption) (*models.Issue, error) {
						require.NotNil(t, opts.Body, "body should be sent when set, even if empty")
						assert.Equal(t, "", *opts.Body, "empty body should reach UpdateIssue")
						return &models.Issue{Index: 1, Title: "Test", State: "open"}, nil
					})
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
		},
		{
			name:     "update assignee only",
			title:    "",
			body:     "",
			assignee: "alice",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{Index: 1, Title: "Test", State: "open", Assignees: []*models.User{{UserName: "alice"}}}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "update all fields",
			title:    "New Title",
			body:     "New body",
			bodySet:  true,
			assignee: "bob",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{
						Index:     1,
						Title:     "New Title",
						Body:      "New body",
						State:     "open",
						Assignees: []*models.User{{UserName: "bob"}},
					}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "update with no changes",
			title:    "",
			body:     "",
			assignee: "",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{Index: 1, Title: "Test", State: "open"}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "update error",
			title:    "New Title",
			body:     "",
			assignee: "",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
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

			var body *string
			if tt.bodySet {
				b := tt.body
				body = &b
			}
			err := doUpdate(mockOut, mockSvc, "owner", "repo", 1, tt.title, body, tt.assignee)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
