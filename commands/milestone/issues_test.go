package milestone

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIssuesCmd(t *testing.T) {
	cmd := IssuesCmd()
	assert.Equal(t, "issues", cmd.Name)
	assert.Equal(t, "<milestone-id-or-name>", cmd.ArgsUsage)

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	for _, want := range []string{"repo", "state", "output", "fields"} {
		assert.True(t, names[want], "missing flag %s", want)
	}
}
