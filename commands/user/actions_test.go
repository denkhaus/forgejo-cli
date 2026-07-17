package user

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestDoListUserSecrets(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully lists secrets",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListUserActionSecrets(gomock.Any()).Return([]*models.Secret{{Name: "secret1"}}, nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListUserActionSecrets(gomock.Any()).Return(nil, errors.New("list failed"))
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

			err := doListUserSecrets(mockOut, mockSvc)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoSetUserSecret(t *testing.T) {
	tests := []struct {
		name       string
		secretName string
		secretData string
		setupMock  func(*mocks.MockForgejoService)
		wantErr    bool
	}{
		{
			name:       "successfully sets secret",
			secretName: "my-secret",
			secretData: "secret-value",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().CreateUserActionSecret(gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:       "returns error on service failure",
			secretName: "my-secret",
			secretData: "secret-value",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().CreateUserActionSecret(gomock.Any()).Return(errors.New("create failed"))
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

			err := doSetUserSecret(mockOut, mockSvc, tt.secretName, tt.secretData)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoDeleteUserSecret(t *testing.T) {
	tests := []struct {
		name       string
		secretName string
		setupMock  func(*mocks.MockForgejoService)
		wantErr    bool
	}{
		{
			name:       "successfully deletes secret",
			secretName: "my-secret",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DeleteUserActionSecret("my-secret").Return(nil)
			},
			wantErr: false,
		},
		{
			name:       "returns error on service failure",
			secretName: "my-secret",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DeleteUserActionSecret("my-secret").Return(errors.New("delete failed"))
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

			err := doDeleteUserSecret(mockOut, mockSvc, tt.secretName)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoListUserVariables(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully lists variables",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListUserActionVariables(gomock.Any()).Return([]*models.ActionVariable{{Name: "var1"}}, nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListUserActionVariables(gomock.Any()).Return(nil, errors.New("list failed"))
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

			err := doListUserVariables(mockOut, mockSvc)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoGetUserVariable(t *testing.T) {
	tests := []struct {
		name      string
		varName   string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:    "successfully gets variable",
			varName: "my-var",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().GetUserActionVariable("my-var").Return(&models.ActionVariable{Name: "my-var"}, nil)
			},
			wantErr: false,
		},
		{
			name:    "returns error on service failure",
			varName: "my-var",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().GetUserActionVariable("my-var").Return(nil, errors.New("not found"))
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

			err := doGetUserVariable(mockOut, mockSvc, tt.varName)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoSetUserVariable(t *testing.T) {
	tests := []struct {
		name      string
		varName   string
		varValue  string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:     "successfully sets variable",
			varName:  "my-var",
			varValue: "var-value",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().CreateUserActionVariable(gomock.Any(), gomock.Any()).Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "returns error on service failure",
			varName:  "my-var",
			varValue: "var-value",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().CreateUserActionVariable(gomock.Any(), gomock.Any()).Return(errors.New("create failed"))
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

			err := doSetUserVariable(mockOut, mockSvc, tt.varName, tt.varValue)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoDeleteUserVariable(t *testing.T) {
	tests := []struct {
		name      string
		varName   string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:    "successfully deletes variable",
			varName: "my-var",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DeleteUserActionVariable("my-var").Return(nil)
			},
			wantErr: false,
		},
		{
			name:    "returns error on service failure",
			varName: "my-var",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DeleteUserActionVariable("my-var").Return(errors.New("delete failed"))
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

			err := doDeleteUserVariable(mockOut, mockSvc, tt.varName)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoSearchUserRunnerJobs(t *testing.T) {
	tests := []struct {
		name      string
		labels    string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:   "successfully searches jobs",
			labels: "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().SearchUserRunnerJobs(gomock.Any()).Return([]*models.ActionRunJob{{ID: 1}}, nil)
			},
			wantErr: false,
		},
		{
			name:   "successfully searches jobs with labels",
			labels: "linux,x64",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().SearchUserRunnerJobs(gomock.Any()).Return([]*models.ActionRunJob{{ID: 1}}, nil)
			},
			wantErr: false,
		},
		{
			name:   "returns error on service failure",
			labels: "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().SearchUserRunnerJobs(gomock.Any()).Return(nil, errors.New("search failed"))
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

			err := doSearchUserRunnerJobs(mockOut, mockSvc, tt.labels)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestSplitCSV(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "splits single value",
			input:    "linux",
			expected: []string{"linux"},
		},
		{
			name:     "splits multiple values",
			input:    "linux,x64,amd64",
			expected: []string{"linux", "x64", "amd64"},
		},
		{
			name:     "trims whitespace",
			input:    "linux , x64 , amd64",
			expected: []string{"linux", "x64", "amd64"},
		},
		{
			name:     "filters empty values",
			input:    "linux,,x64",
			expected: []string{"linux", "x64"},
		},
		{
			name:     "handles empty string",
			input:    "",
			expected: []string{},
		},
		{
			name:     "handles trailing comma",
			input:    "linux,x64,",
			expected: []string{"linux", "x64"},
		},
		{
			name:     "handles leading comma",
			input:    ",linux,x64",
			expected: []string{"linux", "x64"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := splitCSV(tt.input)
			require.Equal(t, tt.expected, result)
		})
	}
}
