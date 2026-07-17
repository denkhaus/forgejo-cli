package block

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestBlockCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "block", cmd.Name)
	assert.Len(t, cmd.Commands, 4)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["user"])
	assert.True(t, names["org"])
	assert.True(t, names["unblock"])
	assert.True(t, names["list"])
}

func TestDoBlockUser(t *testing.T) {
	tests := []struct {
		name      string
		username  string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:     "successfully blocks user",
			username: "testuser",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().BlockUser("testuser").Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "returns error on service failure",
			username: "testuser",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().BlockUser("testuser").Return(errors.New("block failed"))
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

			err := doBlockUser(mockOut, mockSvc, tt.username)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoBlockOrg(t *testing.T) {
	tests := []struct {
		name      string
		org       string
		username  string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:     "successfully blocks user from org",
			org:      "testorg",
			username: "testuser",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().BlockOrgUser("testorg", "testuser").Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "returns error on service failure",
			org:      "testorg",
			username: "testuser",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().BlockOrgUser("testorg", "testuser").Return(errors.New("block failed"))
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

			err := doBlockOrg(mockOut, mockSvc, tt.org, tt.username)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoUnblockUser(t *testing.T) {
	tests := []struct {
		name      string
		username  string
		org       string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:     "successfully unblocks user without org",
			username: "testuser",
			org:      "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().UnblockUser("testuser").Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "successfully unblocks user from org",
			username: "testuser",
			org:      "testorg",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().UnblockOrgUser("testorg", "testuser").Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "returns error on service failure",
			username: "testuser",
			org:      "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().UnblockUser("testuser").Return(errors.New("unblock failed"))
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

			err := doUnblockUser(mockOut, mockSvc, tt.username, tt.org)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoListBlockedUsers(t *testing.T) {
	tests := []struct {
		name      string
		org       string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully lists blocked users",
			org:  "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListBlockedUsers(gomock.Any()).Return([]*models.BlockedUser{{BlockID: 1}, {BlockID: 2}}, nil)
			},
			wantErr: false,
		},
		{
			name: "successfully lists org blocked users",
			org:  "testorg",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListOrgBlockedUsers("testorg", gomock.Any()).Return([]*models.BlockedUser{{BlockID: 1}, {BlockID: 2}}, nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			org:  "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListBlockedUsers(gomock.Any()).Return(nil, errors.New("list failed"))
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

			err := doListBlockedUsers(mockOut, mockSvc, tt.org)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
