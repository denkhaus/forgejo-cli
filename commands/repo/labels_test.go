package repo

import (
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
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
}
