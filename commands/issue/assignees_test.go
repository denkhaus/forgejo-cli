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

func TestAssigneesCmd(t *testing.T) {
	cmd := AssigneesCmd()
	assert.Equal(t, "assignees", cmd.Name)
	assert.Contains(t, cmd.Aliases, "assignee")
	assert.Equal(t, "<issue-number>", cmd.ArgsUsage)
	assert.Len(t, cmd.Flags, 4)    // repo + set + add + remove
	assert.Len(t, cmd.Commands, 1) // list subcommand
}

func TestDoSetAssignees(t *testing.T) {
	tests := []struct {
		name        string
		set         string
		add         string
		remove      string
		setupMock   func(*mocks.MockForgejoService)
		setupOutput func(*mocks.MockOutputService)
		wantErr     bool
	}{
		{
			name:   "set assignees (replace)",
			set:    "alice,bob",
			add:    "",
			remove: "",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{
						Index:     1,
						Title:     "Test",
						Assignees: []*models.User{{UserName: "alice"}, {UserName: "bob"}},
					}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:   "add assignees to existing",
			set:    "",
			add:    "charlie",
			remove: "",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					GetIssue("owner", "repo", int64(1)).
					Return(&models.Issue{
						Index:     1,
						Assignees: []*models.User{{UserName: "alice"}},
					}, nil)
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{
						Index:     1,
						Title:     "Test",
						Assignees: []*models.User{{UserName: "alice"}, {UserName: "charlie"}},
					}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:   "remove assignee",
			set:    "",
			add:    "",
			remove: "alice",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					GetIssue("owner", "repo", int64(1)).
					Return(&models.Issue{
						Index:     1,
						Assignees: []*models.User{{UserName: "alice"}, {UserName: "bob"}},
					}, nil)
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{
						Index:     1,
						Title:     "Test",
						Assignees: []*models.User{{UserName: "bob"}},
					}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:   "add and remove together",
			set:    "",
			add:    "charlie",
			remove: "alice",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					GetIssue("owner", "repo", int64(1)).
					Return(&models.Issue{
						Index:     1,
						Assignees: []*models.User{{UserName: "alice"}, {UserName: "bob"}},
					}, nil)
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{
						Index:     1,
						Title:     "Test",
						Assignees: []*models.User{{UserName: "bob"}, {UserName: "charlie"}},
					}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:   "add duplicate assignee (no-op)",
			set:    "",
			add:    "alice",
			remove: "",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					GetIssue("owner", "repo", int64(1)).
					Return(&models.Issue{
						Index:     1,
						Assignees: []*models.User{{UserName: "alice"}, {UserName: "bob"}},
					}, nil)
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{
						Index:     1,
						Title:     "Test",
						Assignees: []*models.User{{UserName: "alice"}, {UserName: "bob"}},
					}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:   "get issue error",
			set:    "",
			add:    "charlie",
			remove: "",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					GetIssue("owner", "repo", int64(1)).
					Return(nil, errors.New("get failed"))
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			},
			wantErr: true,
		},
		{
			name:   "update issue error",
			set:    "alice",
			add:    "",
			remove: "",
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

			err := doSetAssignees(mockOut, mockSvc, "owner", "repo", 1, tt.set, tt.add, tt.remove)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
