package repo

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestLabelsCmd(t *testing.T) {
	cmd := LabelsCmd()
	assert.Equal(t, "labels", cmd.Name)
	assert.Len(t, cmd.Commands, 4)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["list"])
	assert.True(t, names["create"])
	assert.True(t, names["update"])
	assert.True(t, names["delete"])
}

func TestResolveLabelID(t *testing.T) {
	t.Run("numeric input returns id directly", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		// No service calls expected for numeric input.
		svc := mocks.NewMockForgejoService(ctrl)
		id, err := resolveLabelID(svc, "owner", "repo", "42")
		assert.NoError(t, err)
		assert.Equal(t, int64(42), id)
	})

	t.Run("name input resolves via service", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		svc := mocks.NewMockForgejoService(ctrl)
		svc.EXPECT().
			ListRepoLabels("owner", "repo", forgejo_sdk.ListLabelsOptions{}).
			Return([]*models.Label{{ID: 5, Name: "bug"}}, nil)

		id, err := resolveLabelID(svc, "owner", "repo", "bug")
		assert.NoError(t, err)
		assert.Equal(t, int64(5), id)
	})

	t.Run("nonexistent name returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		svc := mocks.NewMockForgejoService(ctrl)
		svc.EXPECT().
			ListRepoLabels("owner", "repo", forgejo_sdk.ListLabelsOptions{}).
			Return([]*models.Label{{ID: 1, Name: "bug"}}, nil)

		_, err := resolveLabelID(svc, "owner", "repo", "ghost")
		assert.Error(t, err)
	})
}

func TestPerformListLabels(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedLabels := []*models.Label{
			{ID: 1, Name: "bug", Color: "#ff0000"},
			{ID: 2, Name: "enhancement", Color: "#00ff00"},
		}

		mockSvc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return(expectedLabels, nil)
		mockOutput.EXPECT().PrintLabels(expectedLabels).Return(nil)

		err := performListLabels(mockOutput, mockSvc, "owner", "repo")
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return(nil, errors.New("API error"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performListLabels(mockOutput, mockSvc, "owner", "repo")
		require.Error(t, err)
	})
}

func TestPerformCreateLabel(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedLabel := &models.Label{
			ID:          123,
			Name:        "priority",
			Color:       "#ff00ff",
			Description: "High priority issues",
		}

		mockSvc.EXPECT().
			CreateRepoLabel("owner", "repo", gomock.Any()).
			Return(expectedLabel, nil)
		mockOutput.EXPECT().Print(expectedLabel).Return(nil)

		err := performCreateLabel(mockOutput, mockSvc, "owner", "repo", "priority", "#ff00ff", "High priority issues")
		require.NoError(t, err)
	})

	t.Run("success minimal", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedLabel := &models.Label{
			ID:   456,
			Name: "feature",
		}

		mockSvc.EXPECT().
			CreateRepoLabel("owner", "repo", gomock.Any()).
			Return(expectedLabel, nil)
		mockOutput.EXPECT().Print(expectedLabel).Return(nil)

		err := performCreateLabel(mockOutput, mockSvc, "owner", "repo", "feature", "", "")
		require.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			CreateRepoLabel("owner", "repo", gomock.Any()).
			Return(nil, errors.New("label already exists"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performCreateLabel(mockOutput, mockSvc, "owner", "repo", "bug", "#ff0000", "")
		require.Error(t, err)
	})
}

func TestPerformDeleteLabel(t *testing.T) {
	t.Run("success by numeric ID", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			DeleteRepoLabel("owner", "repo", int64(42)).
			Return(nil)
		mockOutput.EXPECT().PrintSuccess("Deleted label 42").Return(nil)

		err := performDeleteLabel(mockOutput, mockSvc, "owner", "repo", "42")
		require.NoError(t, err)
	})

	t.Run("success by name", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		// First call to ListRepoLabels to resolve name
		mockSvc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return([]*models.Label{{ID: 99, Name: "wontfix"}}, nil)
		mockSvc.EXPECT().
			DeleteRepoLabel("owner", "repo", int64(99)).
			Return(nil)
		mockOutput.EXPECT().PrintSuccess("Deleted label 99").Return(nil)

		err := performDeleteLabel(mockOutput, mockSvc, "owner", "repo", "wontfix")
		require.NoError(t, err)
	})

	t.Run("label not found - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		// ListRepoLabels returns labels but doesn't contain the target name
		mockSvc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return([]*models.Label{{ID: 1, Name: "bug"}}, nil)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performDeleteLabel(mockOutput, mockSvc, "owner", "repo", "nonexistent")
		require.Error(t, err)
	})

	t.Run("delete API error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			DeleteRepoLabel("owner", "repo", int64(1)).
			Return(errors.New("label not found"))
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performDeleteLabel(mockOutput, mockSvc, "owner", "repo", "1")
		require.Error(t, err)
	})
}
