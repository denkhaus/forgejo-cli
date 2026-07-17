package user

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestUserCommand(t *testing.T) {
	cmd := Command()
	require.Equal(t, "user", cmd.Name)
	require.Len(t, cmd.Commands, 5)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	require.True(t, names["heatmap"])
	require.True(t, names["following"])
	require.True(t, names["follow"])
	require.True(t, names["unfollow"])
	require.True(t, names["actions"])
}

func TestDoGetUserHeatmap(t *testing.T) {
	tests := []struct {
		name      string
		username  string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:     "successfully gets heatmap",
			username: "testuser",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().GetUserHeatmap("testuser").Return([]*models.UserHeatmapData{{Contributions: 5}}, nil)
			},
			wantErr: false,
		},
		{
			name:     "returns error on service failure",
			username: "testuser",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().GetUserHeatmap("testuser").Return(nil, errors.New("not found"))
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

			err := doGetUserHeatmap(mockOut, mockSvc, tt.username)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoListFollowing(t *testing.T) {
	tests := []struct {
		name      string
		limit     int
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:  "successfully lists following",
			limit: 10,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListMyFollowing(gomock.Any()).Return([]*models.User{{UserName: "user1"}, {UserName: "user2"}}, nil)
			},
			wantErr: false,
		},
		{
			name:  "returns error on service failure",
			limit: 10,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListMyFollowing(gomock.Any()).Return(nil, errors.New("list failed"))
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

			err := doListFollowing(mockOut, mockSvc, tt.limit)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoFollowUser(t *testing.T) {
	tests := []struct {
		name      string
		username  string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:     "successfully follows user",
			username: "testuser",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().FollowUser("testuser").Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "returns error on service failure",
			username: "testuser",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().FollowUser("testuser").Return(errors.New("follow failed"))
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

			err := doFollowUser(mockOut, mockSvc, tt.username)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoUnfollowUser(t *testing.T) {
	tests := []struct {
		name      string
		username  string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:     "successfully unfollows user",
			username: "testuser",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().UnfollowUser("testuser").Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "returns error on service failure",
			username: "testuser",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().UnfollowUser("testuser").Return(errors.New("unfollow failed"))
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

			err := doUnfollowUser(mockOut, mockSvc, tt.username)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoListUserRunners(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully lists runners",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListUserRunners(gomock.Any()).Return([]*models.ActionRunner{{ID: 1}, {ID: 2}}, nil)
			},
			wantErr: false,
		},
		{
			name: "successfully lists all runners with pagination",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListUserRunners(gomock.Any()).Return([]*models.ActionRunner{{ID: 1}, {ID: 2}}, nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListUserRunners(gomock.Any()).Return(nil, errors.New("list failed"))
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
				mockOut.EXPECT().PrintActionRunners(gomock.Any()).Return(nil)
			} else {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			}

			fetchAll := tt.name == "successfully lists all runners with pagination"
			err := doListUserRunners(mockOut, mockSvc, 1, 5, fetchAll)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoViewUserRunner(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully views runner",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().GetUserRunner(int64(1)).Return(&models.ActionRunner{ID: 1}, nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().GetUserRunner(int64(1)).Return(nil, errors.New("not found"))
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
				mockOut.EXPECT().PrintActionRunnerView(gomock.Any()).Return(nil)
			} else {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			}

			err := doViewUserRunner(mockOut, mockSvc, 1)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoDeleteUserRunner(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully deletes runner",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DeleteUserRunner(int64(1)).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DeleteUserRunner(int64(1)).Return(errors.New("delete failed"))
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

			err := doDeleteUserRunner(mockOut, mockSvc, 1)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoGetUserRunnerRegistrationToken(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully gets token",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().GetMyRunnerRegistrationToken().Return(&models.RegistrationToken{Token: "abc123"}, nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().GetMyRunnerRegistrationToken().Return(nil, errors.New("failed"))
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
				mockOut.EXPECT().PrintRegistrationToken(gomock.Any()).Return(nil)
			} else {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			}

			err := doGetUserRunnerRegistrationToken(mockOut, mockSvc)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
