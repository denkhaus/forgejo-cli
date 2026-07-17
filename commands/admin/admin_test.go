package admin

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestAdminCommand(t *testing.T) {
	cmd := Command()
	require.Equal(t, "admin", cmd.Name)
	require.Equal(t, "Administrator operations (requires an admin token)", cmd.Usage)
	require.Len(t, cmd.Commands, 2)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	require.True(t, names["cron-list"])
	require.True(t, names["cron-run"])
}

func TestDoListCronTasks(t *testing.T) {
	tests := []struct {
		name      string
		limit     int
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:  "successfully lists cron tasks",
			limit: 20,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListCronTasks(gomock.Any()).Return([]*models.Cron{{Name: "cleanup"}, {Name: "index"}}, nil)
			},
			wantErr: false,
		},
		{
			name:  "returns error on service failure",
			limit: 20,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListCronTasks(gomock.Any()).Return(nil, errors.New("list failed"))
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
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			} else {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			}

			err := doListCronTasks(mockOut, mockSvc, tt.limit)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoRunCronTask(t *testing.T) {
	tests := []struct {
		name      string
		taskName  string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:     "successfully runs cron task",
			taskName: "cleanup",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().RunCronTask("cleanup").Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "returns error on service failure",
			taskName: "cleanup",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().RunCronTask("cleanup").Return(errors.New("run failed"))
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
				mockOut.EXPECT().PrintSuccess(gomock.Any()).Return(nil)
			} else {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			}

			err := doRunCronTask(mockOut, mockSvc, tt.taskName)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestPerformCronList(t *testing.T) {
	tests := []struct {
		name      string
		limit     int
		setupMock func(*mocks.MockForgejoService, *mocks.MockOutputService)
		wantErr   bool
	}{
		{
			name:  "successfully lists cron tasks",
			limit: 20,
			setupMock: func(m *mocks.MockForgejoService, o *mocks.MockOutputService) {
				m.EXPECT().ListCronTasks(gomock.Any()).Return([]*models.Cron{{Name: "cleanup"}, {Name: "index"}}, nil)
				o.EXPECT().Print(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:  "returns error on service failure",
			limit: 20,
			setupMock: func(m *mocks.MockForgejoService, o *mocks.MockOutputService) {
				m.EXPECT().ListCronTasks(gomock.Any()).Return(nil, errors.New("list failed"))
				o.EXPECT().PrintError(gomock.Any()).Return(nil)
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

			tt.setupMock(mockSvc, mockOut)

			err := performCronList(mockOut, mockSvc, tt.limit)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestPerformCronRun(t *testing.T) {
	tests := []struct {
		name      string
		taskName  string
		setupMock func(*mocks.MockForgejoService, *mocks.MockOutputService)
		wantErr   bool
	}{
		{
			name:     "successfully runs cron task",
			taskName: "cleanup",
			setupMock: func(m *mocks.MockForgejoService, o *mocks.MockOutputService) {
				m.EXPECT().RunCronTask("cleanup").Return(nil)
				o.EXPECT().PrintSuccess(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "returns error on service failure",
			taskName: "cleanup",
			setupMock: func(m *mocks.MockForgejoService, o *mocks.MockOutputService) {
				m.EXPECT().RunCronTask("cleanup").Return(errors.New("run failed"))
				o.EXPECT().PrintError(gomock.Any()).Return(nil)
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

			tt.setupMock(mockSvc, mockOut)

			err := performCronRun(mockOut, mockSvc, tt.taskName)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
