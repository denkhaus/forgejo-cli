package actions

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestActionsCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "actions", cmd.Name)
	assert.Len(t, cmd.Commands, 3)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["secret-list"])
	assert.True(t, names["secret-set"])
	assert.True(t, names["secret-delete"])
}
