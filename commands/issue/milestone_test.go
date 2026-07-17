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

func TestMilestoneCmd(t *testing.T) {
	cmd := MilestoneCmd()
	assert.Equal(t, "milestone", cmd.Name)
	assert.Contains(t, cmd.Aliases, "ms")
	assert.Len(t, cmd.Commands, 2) // set + clear
}

func TestDoSetMilestone(t *testing.T) {
	tests := []struct {
		name        string
		milestone   string
		setupMock   func(*mocks.MockForgejoService)
		setupOutput func(*mocks.MockOutputService)
		wantErr     bool
	}{
		{
			name:      "set milestone by numeric ID",
			milestone: "123",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{
						Index:     1,
						Title:     "Test",
						Milestone: &models.Milestone{ID: 123, Title: "v1.0"},
					}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:      "set milestone by name",
			milestone: "v1.0",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					GetMilestoneByName("owner", "repo", "v1.0").
					Return(&models.Milestone{ID: 5, Title: "v1.0"}, nil)
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{
						Index:     1,
						Title:     "Test",
						Milestone: &models.Milestone{ID: 5, Title: "v1.0"},
					}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:      "milestone not found",
			milestone: "nonexistent",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					GetMilestoneByName("owner", "repo", "nonexistent").
					Return(nil, errors.New("milestone not found"))
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			},
			wantErr: true,
		},
		{
			name:      "update issue error",
			milestone: "123",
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

			err := doSetMilestone(mockOut, mockSvc, "owner", "repo", 1, tt.milestone)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoClearMilestone(t *testing.T) {
	tests := []struct {
		name        string
		setupMock   func(*mocks.MockForgejoService)
		setupOutput func(*mocks.MockOutputService)
		wantErr     bool
	}{
		{
			name: "clear milestone successfully",
			setupMock: func(mockSvc *mocks.MockForgejoService) {
				mockSvc.EXPECT().
					UpdateIssue("owner", "repo", int64(1), gomock.Any()).
					Return(&models.Issue{Index: 1, Title: "Test"}, nil)
			},
			setupOutput: func(mockOut *mocks.MockOutputService) {
				mockOut.EXPECT().PrintSuccess("Cleared milestone for issue #1").Return(nil)
			},
			wantErr: false,
		},
		{
			name: "clear milestone error",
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

			err := doClearMilestone(mockOut, mockSvc, "owner", "repo", 1)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestResolveMilestoneNameToID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)

	t.Run("resolves numeric ID directly", func(t *testing.T) {
		id, err := resolveMilestoneNameToID(mockSvc, "owner", "repo", "123")
		require.NoError(t, err)
		assert.Equal(t, int64(123), id)
	})

	t.Run("resolves name to ID via API", func(t *testing.T) {
		mockSvc.EXPECT().
			GetMilestoneByName("owner", "repo", "v1.0").
			Return(&models.Milestone{ID: 5, Title: "v1.0"}, nil)

		id, err := resolveMilestoneNameToID(mockSvc, "owner", "repo", "v1.0")
		require.NoError(t, err)
		assert.Equal(t, int64(5), id)
	})

	t.Run("returns error when milestone not found", func(t *testing.T) {
		mockSvc.EXPECT().
			GetMilestoneByName("owner", "repo", "nonexistent").
			Return(nil, errors.New("not found"))

		_, err := resolveMilestoneNameToID(mockSvc, "owner", "repo", "nonexistent")
		assert.Error(t, err)
	})
}
