package release

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReleaseCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "release", cmd.Name)
	assert.Len(t, cmd.Commands, 6)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["list"])
	assert.True(t, names["view"])
	assert.True(t, names["create"])
	assert.True(t, names["update"])
	assert.True(t, names["delete"])
	assert.True(t, names["assets"])
}
