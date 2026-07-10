package org

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOrgCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "org", cmd.Name)
	assert.Len(t, cmd.Commands, 8)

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
}
