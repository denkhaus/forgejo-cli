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

func TestDeadlineCmd(t *testing.T) {
	cmd := DeadlineCmd()
	assert.Equal(t, "deadline", cmd.Name)
	assert.Len(t, cmd.Commands, 2) // set + clear
}

func TestDoSetDeadline(t *testing.T) {
	tests := []struct {
		name        string
		dueDate     string
		setupMock   func(*mocks.MockForgejoService)
		setupOutput func(*mocks.MockOutputService)
		wantErr     bool
	}{
		{
			name:    "set deadline with YYYY-MM-DD format",
			dueDate: "2024-12-31",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{
						Index: 1,
						Title: "Test",
					}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:    "set deadline with RFC3339 format",
			dueDate: "2024-12-31T23:59:59Z",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{
						Index: 1,
						Title: "Test",
					}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:    "invalid date format",
			dueDate: "invalid-date",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				// No mock setup - should fail during ParseDate before API call
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				// No output expected - fails during ParseDate
			},
			wantErr: true,
		},
		{
			name:    "update issue error",
			dueDate: "2024-12-31",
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

			err := doSetDeadline(mockOut, mockSvc, "owner", "repo", 1, tt.dueDate)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoClearDeadline(t *testing.T) {
	tests := []struct {
		name        string
		setupMock   func(*mocks.MockForgejoService)
		setupOutput func(*mocks.MockOutputService)
		wantErr     bool
	}{
		{
			name: "clear deadline successfully",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{Index: 1, Title: "Test"}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().PrintSuccess("Cleared due date for issue #1").Return(nil)
			},
			wantErr: false,
		},
		{
			name: "clear deadline error",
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

			err := doClearDeadline(mockOut, mockSvc, "owner", "repo", 1)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
