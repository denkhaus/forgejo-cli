package block

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBlockCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "block", cmd.Name)
	assert.Len(t, cmd.Commands, 4)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["user"])
	assert.True(t, names["org"])
	assert.True(t, names["unblock"])
	assert.True(t, names["list"])
}
