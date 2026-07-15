package org

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestOrgCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "org", cmd.Name)
	assert.Len(t, cmd.Commands, 9)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["list"])
	assert.True(t, names["show"])
	assert.True(t, names["create"])
	assert.True(t, names["delete"])
	assert.True(t, names["rename"])
	assert.True(t, names["repos"])
	assert.True(t, names["members"])
	assert.True(t, names["teams"])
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
