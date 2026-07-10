package user

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUserCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "user", cmd.Name)
	assert.Len(t, cmd.Commands, 4)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["heatmap"])
	assert.True(t, names["following"])
	assert.True(t, names["follow"])
	assert.True(t, names["unfollow"])
}
