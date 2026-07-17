package milestone

import (
	"errors"
	"testing"
	"time"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPerformCreateMilestone(t *testing.T) {
	t.Run("creates milestone with title only", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedMilestone := defaultMilestone(1, "v1.0")

		mockSvc.EXPECT().
			CreateMilestone("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.CreateMilestoneOption) (*models.Milestone, error) {
				require.Equal(t, "v1.0", opts.Title)
				return expectedMilestone, nil
			})

		opts := forgejo_sdk.CreateMilestoneOption{Title: "v1.0"}
		err := performCreateMilestone(mockOutput, mockSvc, "owner", "repo", opts)
		require.NoError(t, err)
	})

	t.Run("creates milestone with all fields", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedMilestone := defaultMilestone(2, "v2.0")

		mockSvc.EXPECT().
			CreateMilestone("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.CreateMilestoneOption) (*models.Milestone, error) {
				require.Equal(t, "v2.0", opts.Title)
				require.Equal(t, "Full description", opts.Description)
				require.Equal(t, models.StateType("open"), opts.State)
				require.NotNil(t, opts.Deadline)
				return expectedMilestone, nil
			})

		due := time.Now()
		opts := forgejo_sdk.CreateMilestoneOption{
			Title:       "v2.0",
			Description: "Full description",
			State:       models.StateType("open"),
			Deadline:    &due,
		}
		err := performCreateMilestone(mockOutput, mockSvc, "owner", "repo", opts)
		require.NoError(t, err)
	})

	t.Run("creates milestone with closed state", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedMilestone := defaultMilestone(3, "v3.0")
		expectedMilestone.State = models.StateType("closed")

		mockSvc.EXPECT().
			CreateMilestone("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.CreateMilestoneOption) (*models.Milestone, error) {
				require.Equal(t, models.StateType("closed"), opts.State)
				return expectedMilestone, nil
			})

		opts := forgejo_sdk.CreateMilestoneOption{
			Title: "v3.0",
			State: models.StateType("closed"),
		}
		err := performCreateMilestone(mockOutput, mockSvc, "owner", "repo", opts)
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			CreateMilestone("owner", "repo", gomock.Any()).
			Return(nil, errors.New("API error"))

		opts := forgejo_sdk.CreateMilestoneOption{Title: "v1.0"}
		err := performCreateMilestone(mockOutput, mockSvc, "owner", "repo", opts)
		require.Error(t, err)
	})
}
