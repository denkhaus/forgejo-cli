package repo

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSearchCmd(t *testing.T) {
	cmd := SearchCmd()
	assert.Equal(t, "search", cmd.Name)
	assert.Equal(t, []string{"find"}, cmd.Aliases)

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["query"])
	assert.True(t, names["topic"])
	assert.True(t, names["private"])
	assert.True(t, names["limit"])
}
