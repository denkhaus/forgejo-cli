package actions

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestParseInputs(t *testing.T) {
	t.Run("nil slice yields nil", func(t *testing.T) {
		got, err := parseInputs(nil)
		require.NoError(t, err)
		require.Nil(t, got)
	})
	t.Run("empty slice yields nil", func(t *testing.T) {
		got, err := parseInputs([]string{})
		require.NoError(t, err)
		require.Nil(t, got)
	})

	tests := []struct {
		name    string
		raw     []string
		want    map[string]any
		wantErr bool
	}{
		{
			name: "single key=value",
			raw:  []string{"env=staging"},
			want: map[string]any{"env": "staging"},
		},
		{
			name: "multiple key=value",
			raw:  []string{"env=staging", "debug=true"},
			want: map[string]any{"env": "staging", "debug": "true"},
		},
		{
			name: "value may contain equals",
			raw:  []string{"msg=a=b"},
			want: map[string]any{"msg": "a=b"},
		},
		{
			name: "empty value is allowed",
			raw:  []string{"env="},
			want: map[string]any{"env": ""},
		},
		{
			name:    "missing equals errors",
			raw:     []string{"nokeyval"},
			wantErr: true,
		},
		{
			name:    "empty key errors",
			raw:     []string{"=val"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseInputs(tt.raw)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestDoDispatchWorkflow(t *testing.T) {
	tests := []struct {
		name      string
		ref       string
		inputs    map[string]any
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:   "dispatches with ref and inputs",
			ref:    "main",
			inputs: map[string]any{"environment": "staging"},
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DispatchWorkflow("owner", "repo", "deploy.yml", forgejo_sdk.WorkflowDispatchOption{
					Ref:    "main",
					Inputs: map[string]any{"environment": "staging"},
				}).Return(&models.ActionRun{}, nil)
			},
			wantErr: false,
		},
		{
			name: "dispatches without ref or inputs",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DispatchWorkflow("owner", "repo", "deploy.yml", forgejo_sdk.WorkflowDispatchOption{}).
					Return(&models.ActionRun{}, nil)
			},
			wantErr: false,
		},
		{
			name: "returns error on service failure",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DispatchWorkflow("owner", "repo", "deploy.yml", gomock.Any()).
					Return(nil, errors.New("dispatch failed"))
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

			err := doDispatchWorkflow(mockOut, mockSvc, "owner", "repo", "deploy.yml", tt.ref, tt.inputs)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
