package pr

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// StateType is an alias to match the models.StateType
type StateType = models.StateType

func TestValidatePRForMerge(t *testing.T) {
	tests := []struct {
		name            string
		pr              *models.PullRequest
		expectError     bool
		expectPrint     bool // whether Print should be called (for warnings)
		expectPrintErr  bool // whether PrintError should be called
	}{
		{
			name:           "valid open and mergeable PR",
			pr:             &models.PullRequest{Index: 1, State: StateType(constants.StateOpen), Mergeable: true, HasMerged: false},
			expectError:    false,
			expectPrint:    false,
			expectPrintErr: false,
		},
		{
			name:           "closed PR should fail",
			pr:             &models.PullRequest{Index: 2, State: StateType(constants.StateClosed), Mergeable: true, HasMerged: false},
			expectError:    true,
			expectPrint:    false,
			expectPrintErr: true,
		},
		{
			name:           "already merged PR should fail",
			pr:             &models.PullRequest{Index: 3, State: StateType(constants.StateOpen), Mergeable: true, HasMerged: true},
			expectError:    true,
			expectPrint:    false,
			expectPrintErr: true,
		},
		{
			name:           "PR with merge conflicts should fail",
			pr:             &models.PullRequest{Index: 4, State: StateType(constants.StateOpen), Mergeable: false, HasMerged: false},
			expectError:    true,
			expectPrint:    true, // warning about merge conflicts (multiple prints)
			expectPrintErr: true,
		},
		{
			name:           "closed and merged PR should fail",
			pr:             &models.PullRequest{Index: 5, State: StateType(constants.StateClosed), Mergeable: true, HasMerged: true},
			expectError:    true,
			expectPrint:    false,
			expectPrintErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockOutput := mocks.NewMockOutputService(ctrl)

			// Set up expectations based on test case
			if tt.expectPrint {
				mockOutput.EXPECT().Print(gomock.Any()).Return(nil).AnyTimes()
			}
			if tt.expectPrintErr {
				mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)
			}

			err := validatePRForMerge(tt.pr, mockOutput)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
