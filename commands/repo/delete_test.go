package repo

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDeleteCmd(t *testing.T) {
	cmd := DeleteCmd()
	assert.Equal(t, "delete", cmd.Name)
	assert.Equal(t, []string{"rm"}, cmd.Aliases)
	assert.Equal(t, "[owner/repo]", cmd.ArgsUsage)

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["repo"])
	assert.True(t, names["dry-run"])
	assert.True(t, names["force"])
	assert.True(t, names["yes"])
}

func TestConfirmDeleteNonInteractive(t *testing.T) {
	// Under test, stdout is piped (not a TTY), so confirmDelete must refuse
	// rather than risk destroying a repository unattended.
	err := confirmDelete("owner/repo")
	assert.Error(t, err)
}
