package wiki

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUpdateCmd(t *testing.T) {
	cmd := UpdateCmd()
	assert.Equal(t, "update", cmd.Name)
	assert.Equal(t, "<page-name>", cmd.ArgsUsage)
	assert.Contains(t, cmd.Aliases, "edit")

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	for _, want := range []string{"repo", "title", "content", "message"} {
		assert.True(t, names[want], "missing flag %s", want)
	}
}
