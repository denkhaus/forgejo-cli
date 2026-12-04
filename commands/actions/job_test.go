package actions

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestJobCmd(t *testing.T) {
	cmd := JobCmd()
	assert.Equal(t, "job", cmd.Name)
	assert.Len(t, cmd.Commands, 2) // view + rerun
}

func TestDoViewActionRunJob(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOut := mocks.NewMockOutputService(ctrl)

	t.Run("views a job with its steps", func(t *testing.T) {
		job := &models.ActionRunJob{
			ID:      5,
			Name:    "build",
			Status:  "success",
			RunID:   42,
			Attempt: 1,
			Steps: []*models.ActionRunJobStep{
				{Number: 0, Name: "Set up job", Status: "success"},
				{Number: 1, Name: "checkout", Status: "success"},
			},
		}
		mockSvc.EXPECT().GetActionRunJob("owner", "repo", int64(5)).Return(job, nil)

		var got shared.ActionRunJobViewResponse
		mockOut.EXPECT().PrintActionRunJobView(gomock.Any()).
			DoAndReturn(func(v shared.ActionRunJobViewResponse) error {
				got = v
				return nil
			})

		err := doViewActionRunJob(mockOut, mockSvc, "owner", "repo", 5)
		require.NoError(t, err)
		assert.Equal(t, int64(5), got.ID)
		assert.Equal(t, "build", got.Name)
		assert.Equal(t, "success", got.Status)
		assert.Len(t, got.Steps, 2)
		assert.Equal(t, "checkout", got.Steps[1].Name)
	})

	t.Run("returns error on fetch failure", func(t *testing.T) {
		mockSvc.EXPECT().GetActionRunJob("owner", "repo", int64(5)).
			Return(nil, errors.New("job not found"))
		mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doViewActionRunJob(mockOut, mockSvc, "owner", "repo", 5)
		assert.Error(t, err)
	})
}

func TestDoRerunActionJob(t *testing.T) {
	tests := []struct {
		name     string
		rerunErr error
		wantErr  bool
	}{
		{
			name:     "successfully reruns a completed job",
			rerunErr: nil,
			wantErr:  false,
		},
		{
			name:     "surfaces the server's not-completed rejection",
			rerunErr: errors.New("bad request: job may not be completed"),
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockSvc := mocks.NewMockForgejoService(ctrl)
			mockOut := mocks.NewMockOutputService(ctrl)

			mockSvc.EXPECT().RerunActionJob("owner", "repo", int64(5)).Return(tt.rerunErr)
			if tt.wantErr {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			} else {
				mockOut.EXPECT().PrintSuccess(gomock.Any()).Return(nil)
			}

			err := doRerunActionJob(mockOut, mockSvc, "owner", "repo", 5)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
