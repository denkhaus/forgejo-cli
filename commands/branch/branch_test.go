package branch

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBranchCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "branch", cmd.Name)
	assert.Equal(t, []string{"br"}, cmd.Aliases)
	assert.Len(t, cmd.Commands, 5)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["list"])
	assert.True(t, names["create"])
	assert.True(t, names["delete"])
	assert.True(t, names["protect"])
	assert.True(t, names["unprotect"])
}

func TestCreateCmd(t *testing.T) {
	cmd := CreateCmd()
	assert.Equal(t, "create", cmd.Name)
	assert.Equal(t, "<branch-name>", cmd.ArgsUsage)

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["repo"])
	assert.True(t, names["ref"])
}

func TestDeleteCmd(t *testing.T) {
	cmd := DeleteCmd()
	assert.Equal(t, "delete", cmd.Name)
	assert.Equal(t, []string{"del", "rm"}, cmd.Aliases)
	assert.Equal(t, "<branch-name>", cmd.ArgsUsage)
}
