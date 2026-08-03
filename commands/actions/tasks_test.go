package actions

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestTasksCommand(t *testing.T) {
	cmd := tasksCmd()
	require.Equal(t, constants.Tasks, cmd.Name)
	require.Len(t, cmd.Commands, 1)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	require.True(t, names["list"])
}

func TestDoListActionTasks(t *testing.T) {
	tests := []struct {
		name      string
		fetchAll  bool
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully lists tasks",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionTasks("owner", "repo", gomock.Any()).Return([]*models.ActionTask{{ID: 1}, {ID: 2}}, nil)
			},
			wantErr: false,
		},
		{
			name:     "lists all tasks with pagination",
			fetchAll: true,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionTasks("owner", "repo", gomock.Any()).Return([]*models.ActionTask{{ID: 1}, {ID: 2}}, nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionTasks("owner", "repo", gomock.Any()).Return(nil, errors.New("list failed"))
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

			if !tt.wantErr {
				mockOut.EXPECT().PrintActionTasks(gomock.Any()).Return(nil)
			} else {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			}

			err := doListActionTasks(mockOut, mockSvc, "owner", "repo", 1, 5, tt.fetchAll)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
