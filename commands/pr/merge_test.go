package pr

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/output"
)

func TestValidatePRForMerge(t *testing.T) {
	tests := []struct {
		name        string
		pr          *models.PullRequest
		expectError bool
	}{
		{
			name: "valid open and mergeable PR",
			pr: &models.PullRequest{
				Index:     1,
				State:     StateType(constants.StateOpen),
				Mergeable: true,
				HasMerged: false,
			},
			expectError: false,
		},
		{
			name: "closed PR should fail",
			pr: &models.PullRequest{
				Index:     2,
				State:     StateType(constants.StateClosed),
				Mergeable: true,
				HasMerged: false,
			},
			expectError: true,
		},
		{
			name: "already merged PR should fail",
			pr: &models.PullRequest{
				Index:     3,
				State:     StateType(constants.StateOpen),
				Mergeable: true,
				HasMerged: true,
			},
			expectError: true,
		},
		{
			name: "PR with merge conflicts should fail",
			pr: &models.PullRequest{
				Index:     4,
				State:     StateType(constants.StateOpen),
				Mergeable: false,
				HasMerged: false,
			},
			expectError: true,
		},
		{
			name: "closed and merged PR should fail",
			pr: &models.PullRequest{
				Index:     5,
				State:     StateType(constants.StateClosed),
				Mergeable: true,
				HasMerged: true,
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a mock output service
			mockOutput := &mockOutputService{}

			err := validatePRForMerge(tt.pr, mockOutput)

			if tt.expectError && err == nil {
				t.Errorf("expected error but got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("expected no error but got: %v", err)
			}
		})
	}
}

// StateType is an alias to match the models.StateType
type StateType = models.StateType

// mockOutputService implements output.OutputService for testing
type mockOutputService struct{}

func (m *mockOutputService) Print(_ any) error { return nil }
func (m *mockOutputService) PrintError(_ error) error {
	return nil
}
func (m *mockOutputService) PrintSuccess(_ string) error {
	return nil
}
func (m *mockOutputService) PrintIssues(_ []*models.Issue) error {
	return nil
}
func (m *mockOutputService) PrintPullRequests(_ []*models.PullRequest) error {
	return nil
}
func (m *mockOutputService) SetFormat(_ output.Format) {}
func (m *mockOutputService) GetFormat() output.Format  { return output.FormatJSON }

// Ensure mockOutputService implements OutputService
var _ output.OutputService = (*mockOutputService)(nil)
