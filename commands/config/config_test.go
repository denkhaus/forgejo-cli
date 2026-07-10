package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfigCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "config", cmd.Name)
	assert.Equal(t, "Manage forgejo-cli configuration", cmd.Usage)
	assert.Len(t, cmd.Commands, 2)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["show"])
	assert.True(t, names["test"])
}
