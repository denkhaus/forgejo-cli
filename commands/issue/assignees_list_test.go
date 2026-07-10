package issue

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAssigneesListCmd(t *testing.T) {
	cmd := AssigneesListCmd()
	assert.Equal(t, "list", cmd.Name)
	assert.Contains(t, cmd.Aliases, "ls")

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["repo"])
}

func TestAssigneesCmdExposesList(t *testing.T) {
	cmd := AssigneesCmd()

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["list"], "assignees command should expose a list subcommand")
	// The legacy set/add/remove behavior is retained via the parent Action.
	assert.NotNil(t, cmd.Action)
}
