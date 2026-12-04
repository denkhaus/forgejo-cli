package actions

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	forgejo_sdk "github.com/denkhaus/forgejo-sdk/forgejo/v2"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestSplitCSV(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "splits single value",
			input:    "push",
			expected: []string{"push"},
		},
		{
			name:     "splits multiple values",
			input:    "push,pull_request,workflow_dispatch",
			expected: []string{"push", "pull_request", "workflow_dispatch"},
		},
		{
			name:     "trims whitespace",
			input:    "push , pull_request , workflow_dispatch",
			expected: []string{"push", "pull_request", "workflow_dispatch"},
		},
		{
			name:     "filters empty values",
			input:    "push,,pull_request",
			expected: []string{"push", "pull_request"},
		},
		{
			name:     "handles all whitespace",
			input:    "   ,   ,   ",
			expected: []string{},
		},
		{
			name:     "handles empty string",
			input:    "",
			expected: []string{},
		},
		{
			name:     "handles trailing comma",
			input:    "push,pull_request,",
			expected: []string{"push", "pull_request"},
		},
		{
			name:     "handles leading comma",
			input:    ",push,pull_request",
			expected: []string{"push", "pull_request"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := splitCSV(tt.input)
			require.Equal(t, tt.expected, result)
		})
	}
}

func TestDoListActionRuns(t *testing.T) {
	tests := []struct {
		name         string
		eventFilter  string
		statusFilter string
		headSHA      string
		runNumber    int64
		fetchAll     bool
		setupMock    func(*mocks.MockForgejoService)
		wantErr      bool
	}{
		{
			name: "successfully lists runs",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).Return([]*models.ActionRun{{ID: 1}, {ID: 2}}, nil)
			},
			wantErr: false,
		},
		{
			name:        "lists runs with event filter",
			eventFilter: "push,pull_request",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).Return([]*models.ActionRun{{ID: 1}}, nil)
			},
			wantErr: false,
		},
		{
			name:         "lists runs with status filter",
			statusFilter: "success,failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).Return([]*models.ActionRun{{ID: 1}}, nil)
			},
			wantErr: false,
		},
		{
			name:    "lists runs with head SHA",
			headSHA: "abc123",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).Return([]*models.ActionRun{{ID: 1}}, nil)
			},
			wantErr: false,
		},
		{
			name:      "lists runs with run number",
			runNumber: 42,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).Return([]*models.ActionRun{{ID: 1}}, nil)
			},
			wantErr: false,
		},
		{
			name:     "lists all runs with pagination",
			fetchAll: true,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).Return([]*models.ActionRun{{ID: 1}, {ID: 2}}, nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).Return(nil, errors.New("list failed"))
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
				mockOut.EXPECT().PrintActionRuns(gomock.Any()).Return(nil)
			} else {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			}

			err := doListActionRuns(mockOut, mockSvc, "owner", "repo", 1, 5, tt.fetchAll, tt.eventFilter, tt.statusFilter, tt.headSHA, tt.runNumber)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoViewActionRun(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully views run by run-number",
			setupMock: func(m *mocks.MockForgejoService) {
				// run-number 1 resolves to the run with DB id 99
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return([]*models.ActionRun{{ID: 99, Index: 1}}, nil)
				m.EXPECT().GetActionRun("owner", "repo", int64(99)).
					Return(&models.ActionRun{ID: 99, Index: 1}, nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on list failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return(nil, errors.New("list failed"))
			},
			wantErr: true,
		},
		{
			name: "returns error when run-number not found",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return([]*models.ActionRun{}, nil)
			},
			wantErr: true,
		},
		{
			name: "returns error on get failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return([]*models.ActionRun{{ID: 99, Index: 1}}, nil)
				m.EXPECT().GetActionRun("owner", "repo", int64(99)).
					Return(nil, errors.New("not found"))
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
				mockOut.EXPECT().PrintActionRunView(gomock.Any()).Return(nil)
			} else {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			}

			err := doViewActionRun(mockOut, mockSvc, "owner", "repo", 1)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoCancelActionRun(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully cancels run by run-number",
			setupMock: func(m *mocks.MockForgejoService) {
				// run-number 1 resolves to the run with DB id 99
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Cond(func(o forgejo_sdk.ListActionRunsOption) bool {
					return o.RunNumber == 1
				})).Return([]*models.ActionRun{{ID: 99, Index: 1}}, nil)
				m.EXPECT().CancelActionRun("owner", "repo", int64(99)).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on list failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return(nil, errors.New("list failed"))
			},
			wantErr: true,
		},
		{
			name: "returns error when run-number not found",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return([]*models.ActionRun{}, nil)
			},
			wantErr: true,
		},
		{
			name: "returns error on cancel failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return([]*models.ActionRun{{ID: 99, Index: 1}}, nil)
				m.EXPECT().CancelActionRun("owner", "repo", int64(99)).
					Return(errors.New("cancel failed"))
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

			err := doCancelActionRun(mockOut, mockSvc, "owner", "repo", 1)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoRerunActionRun(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully reruns run by run-number",
			setupMock: func(m *mocks.MockForgejoService) {
				// run-number 7 resolves to the run with DB id 42
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Cond(func(o forgejo_sdk.ListActionRunsOption) bool {
					return o.RunNumber == 7
				})).Return([]*models.ActionRun{{ID: 42, Index: 7}}, nil)
				m.EXPECT().RerunActionRun("owner", "repo", int64(42)).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on list failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return(nil, errors.New("list failed"))
			},
			wantErr: true,
		},
		{
			name: "returns error when run-number not found",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return([]*models.ActionRun{}, nil)
			},
			wantErr: true,
		},
		{
			name: "surfaces the server's not-completed rejection",
			setupMock: func(m *mocks.MockForgejoService) {
				// a pending/running run is rejected with 400 by the server
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return([]*models.ActionRun{{ID: 42, Index: 7}}, nil)
				m.EXPECT().RerunActionRun("owner", "repo", int64(42)).
					Return(errors.New("bad request: run may not be completed"))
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

			err := doRerunActionRun(mockOut, mockSvc, "owner", "repo", 7)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoDeleteActionRun(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully deletes run by run-number",
			setupMock: func(m *mocks.MockForgejoService) {
				// run-number 1 resolves to the run with DB id 99
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Cond(func(o forgejo_sdk.ListActionRunsOption) bool {
					return o.RunNumber == 1
				})).Return([]*models.ActionRun{{ID: 99, Index: 1}}, nil)
				m.EXPECT().DeleteActionRun("owner", "repo", int64(99)).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on list failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return(nil, errors.New("list failed"))
			},
			wantErr: true,
		},
		{
			name: "returns error when run-number not found",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return([]*models.ActionRun{}, nil)
			},
			wantErr: true,
		},
		{
			name: "returns error on delete failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return([]*models.ActionRun{{ID: 99, Index: 1}}, nil)
				m.EXPECT().DeleteActionRun("owner", "repo", int64(99)).
					Return(errors.New("delete failed"))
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

			err := doDeleteActionRun(mockOut, mockSvc, "owner", "repo", 1)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoListActionRunJobs(t *testing.T) {
	tests := []struct {
		name      string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name: "successfully lists a run's jobs by run-number",
			setupMock: func(m *mocks.MockForgejoService) {
				// run-number 1 resolves to the run with DB id 99
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Cond(func(o forgejo_sdk.ListActionRunsOption) bool {
					return o.RunNumber == 1
				})).Return([]*models.ActionRun{{ID: 99, Index: 1}}, nil)
				m.EXPECT().ListActionRunJobs("owner", "repo", int64(99)).
					Return([]*models.ActionRunJob{{ID: 5, Name: "build", Status: "success"}}, nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on list-runs failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return(nil, errors.New("list failed"))
			},
			wantErr: true,
		},
		{
			name: "returns error when run-number not found",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return([]*models.ActionRun{}, nil)
			},
			wantErr: true,
		},
		{
			name: "returns error on list-jobs failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
					Return([]*models.ActionRun{{ID: 99, Index: 1}}, nil)
				m.EXPECT().ListActionRunJobs("owner", "repo", int64(99)).
					Return(nil, errors.New("jobs failed"))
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
				mockOut.EXPECT().PrintActionRunJobs(gomock.Any()).Return(nil)
			} else {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			}

			err := doListActionRunJobs(mockOut, mockSvc, "owner", "repo", 1)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
