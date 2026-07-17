package milestone

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// defaultMilestone creates a minimal milestone fixture.
func defaultMilestone(id int64, title string) *models.Milestone {
	return &models.Milestone{
		ID:           id,
		Title:        title,
		State:        models.StateType("open"),
		Description:  "Test description",
		OpenIssues:   5,
		ClosedIssues: 10,
	}
}

// newOutputMock creates a mock that expects PrintMilestones.
func newOutputMock(ctrl *gomock.Controller) *mocks.MockOutputService {
	mockOutput := mocks.NewMockOutputService(ctrl)
	mockOutput.EXPECT().PrintMilestones(gomock.Any()).Return(nil)
	return mockOutput
}

func TestPerformListMilestones(t *testing.T) {
	t.Run("list milestones successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := newOutputMock(ctrl)

		expectedMilestones := []*models.Milestone{
			defaultMilestone(1, "v1.0"),
			defaultMilestone(2, "v2.0"),
		}

		mockSvc.EXPECT().
			ListMilestones("owner", "repo", gomock.Any()).
			Return(expectedMilestones, nil)

		err := performListMilestones(mockOutput, mockSvc, "owner", "repo", "all")
		require.NoError(t, err)
	})

	t.Run("handles empty milestone list", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := newOutputMock(ctrl)

		mockSvc.EXPECT().
			ListMilestones("owner", "repo", gomock.Any()).
			Return([]*models.Milestone{}, nil)

		err := performListMilestones(mockOutput, mockSvc, "owner", "repo", "all")
		require.NoError(t, err)
	})

	t.Run("handles nil milestone slice", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := newOutputMock(ctrl)

		mockSvc.EXPECT().
			ListMilestones("owner", "repo", gomock.Any()).
			Return(nil, nil)

		err := performListMilestones(mockOutput, mockSvc, "owner", "repo", "all")
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListMilestones("owner", "repo", gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performListMilestones(mockOutput, mockSvc, "owner", "repo", "all")
		require.Error(t, err)
	})

	t.Run("filters by state open", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := newOutputMock(ctrl)

		mockSvc.EXPECT().
			ListMilestones("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.ListMilestoneOption) ([]*models.Milestone, error) {
				require.Equal(t, models.StateType("open"), opts.State)
				return []*models.Milestone{defaultMilestone(1, "v1.0")}, nil
			})

		err := performListMilestones(mockOutput, mockSvc, "owner", "repo", "open")
		require.NoError(t, err)
	})

	t.Run("filters by state closed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := newOutputMock(ctrl)

		mockSvc.EXPECT().
			ListMilestones("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.ListMilestoneOption) ([]*models.Milestone, error) {
				require.Equal(t, models.StateType("closed"), opts.State)
				return []*models.Milestone{defaultMilestone(2, "v2.0")}, nil
			})

		err := performListMilestones(mockOutput, mockSvc, "owner", "repo", "closed")
		require.NoError(t, err)
	})
}
