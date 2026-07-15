package user

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestUserCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "user", cmd.Name)
	assert.Len(t, cmd.Commands, 5)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["heatmap"])
	assert.True(t, names["following"])
	assert.True(t, names["follow"])
	assert.True(t, names["unfollow"])
	assert.True(t, names["actions"])

	// actions subgroup (decision #45, Option A): secrets/variables/runners/jobs
	var actions *cli.Command
	for _, sub := range cmd.Commands {
		if sub.Name == "actions" {
			actions = sub
		}
	}
	assert.NotNil(t, actions)
	actionSub := map[string]bool{}
	for _, sub := range actions.Commands {
		actionSub[sub.Name] = true
	}
	assert.True(t, actionSub["secret-list"])
	assert.True(t, actionSub["secret-set"])
	assert.True(t, actionSub["secret-delete"])
	assert.True(t, actionSub["variable-list"])
	assert.True(t, actionSub["variable-get"])
	assert.True(t, actionSub["variable-set"])
	assert.True(t, actionSub["variable-delete"])
	assert.True(t, actionSub["runners"])
	assert.True(t, actionSub["jobs"])
}
