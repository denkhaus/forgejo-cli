package wiki

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWikiCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "wiki", cmd.Name)
	assert.Len(t, cmd.Commands, 5)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["list"])
	assert.True(t, names["get"])
	assert.True(t, names["create"])
	assert.True(t, names["update"])
	assert.True(t, names["delete"])
}
