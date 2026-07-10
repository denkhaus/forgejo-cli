package milestone

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestMilestoneCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "milestone", cmd.Name)
	assert.Equal(t, []string{"ms"}, cmd.Aliases)
	assert.Len(t, cmd.Commands, 6)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["list"])
	assert.True(t, names["view"])
	assert.True(t, names["issues"])
	assert.True(t, names["create"])
	assert.True(t, names["update"])
	assert.True(t, names["delete"])
}

func TestResolveMilestoneID(t *testing.T) {
	t.Run("numeric input returns id directly", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		svc := mocks.NewMockForgejoService(ctrl)
		id, err := resolveMilestoneID(svc, "owner", "repo", "7")
		assert.NoError(t, err)
		assert.Equal(t, int64(7), id)
	})

	t.Run("name input resolves via service", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		svc := mocks.NewMockForgejoService(ctrl)
		svc.EXPECT().
			GetMilestoneByName("owner", "repo", "v1").
			Return(&models.Milestone{ID: 3, Title: "v1"}, nil)

		id, err := resolveMilestoneID(svc, "owner", "repo", "v1")
		assert.NoError(t, err)
		assert.Equal(t, int64(3), id)
	})
}
