package branch

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProtectCmd(t *testing.T) {
	cmd := ProtectCmd()
	assert.Equal(t, "protect", cmd.Name)
	assert.Equal(t, "<branch-name>", cmd.ArgsUsage)

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["repo"])
	assert.True(t, names["required-approvals"])
	assert.True(t, names["enable-push"])
}

func TestUnprotectCmd(t *testing.T) {
	cmd := UnprotectCmd()
	assert.Equal(t, "unprotect", cmd.Name)
	assert.Equal(t, "<branch-name>", cmd.ArgsUsage)
}
