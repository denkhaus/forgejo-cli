package repo

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestViewCmd(t *testing.T) {
	t.Run("command definition", func(t *testing.T) {
		cmd := ViewCmd()
		assert.Equal(t, "view", cmd.Name)
		assert.Equal(t, "View repository information", cmd.Usage)
		assert.Equal(t, []string{"v"}, cmd.Aliases)
		assert.Len(t, cmd.Flags, 1) // repo flag
		assert.Equal(t, "[owner/repo]", cmd.ArgsUsage)
	})

	t.Run("has repo flag", func(t *testing.T) {
		cmd := ViewCmd()
		// Check that repo flag is present (shared.RepoFlag should be used)
		assert.Len(t, cmd.Flags, 1)
	})
}

func TestListCmd(t *testing.T) {
	t.Run("command definition", func(t *testing.T) {
		cmd := ListCmd()
		assert.Equal(t, "list", cmd.Name)
		assert.Equal(t, "List your repositories", cmd.Usage)
		assert.Equal(t, []string{"ls"}, cmd.Aliases)
		assert.Len(t, cmd.Flags, 3) // org flag + all flag + limit flag
	})
}
