package actions

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestActionsCommand(t *testing.T) {
	cmd := Command()
	require.Equal(t, "actions", cmd.Name)
	require.Len(t, cmd.Commands, 15) // + job subgroup (SDK-17.0.2)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	require.True(t, names["secret-list"])
	require.True(t, names["secret-set"])
	require.True(t, names["secret-update"])
	require.True(t, names["secret-delete"])
	require.True(t, names["variable-list"])
	require.True(t, names["variable-get"])
	require.True(t, names["variable-set"])
	require.True(t, names["variable-update"])
	require.True(t, names["variable-delete"])
	require.True(t, names["runs"])
	require.True(t, names["artifacts"])
	require.True(t, names["tasks"])
	require.True(t, names["runners"])
	require.True(t, names["dispatch"])
}

func TestDoListActionSecrets(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully lists secrets",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListRepoActionSecrets("owner", "repo", gomock.Any()).Return([]*models.Secret{{Name: "secret1"}, {Name: "secret2"}}, nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListRepoActionSecrets("owner", "repo", gomock.Any()).Return(nil, errors.New("list failed"))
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

			err := doListActionSecrets(mockOut, mockSvc, "owner", "repo")
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoSetActionSecret(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully sets secret",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().CreateRepoActionSecret("owner", "repo", gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().CreateRepoActionSecret("owner", "repo", gomock.Any()).Return(errors.New("create failed"))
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

			err := doSetActionSecret(mockOut, mockSvc, "owner", "repo", "secret-name", "secret-value")
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoDeleteActionSecret(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully deletes secret",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DeleteRepoActionSecret("owner", "repo", "secret-name").Return(nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DeleteRepoActionSecret("owner", "repo", "secret-name").Return(errors.New("delete failed"))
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

			err := doDeleteActionSecret(mockOut, mockSvc, "owner", "repo", "secret-name")
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoUpdateActionSecret(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully updates secret",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().UpdateRepoActionSecret("owner", "repo", "secret-name", gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().UpdateRepoActionSecret("owner", "repo", "secret-name", gomock.Any()).Return(errors.New("update failed"))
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

			err := doUpdateActionSecret(mockOut, mockSvc, "owner", "repo", "secret-name", "secret-value")
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
