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
		assert.Len(t, cmd.Flags, 3) // all flag + limit flag + page flag
	})
}

func TestCreateCmd(t *testing.T) {
	t.Run("command definition", func(t *testing.T) {
		cmd := CreateCmd()
		assert.Equal(t, "create", cmd.Name)
		assert.Equal(t, "Create a new repository", cmd.Usage)
		assert.Len(t, cmd.Flags, 3) // name, description, private
	})
}

func TestCommand(t *testing.T) {
	t.Run("has all subcommands", func(t *testing.T) {
		cmd := Command()
		assert.Equal(t, "repo", cmd.Name)
		assert.Equal(t, "repository", cmd.Aliases[0])

		names := make(map[string]bool)
		for _, sub := range cmd.Commands {
			names[sub.Name] = true
		}
		assert.True(t, names["view"])
		assert.True(t, names["list"])
		assert.True(t, names["search"])
		assert.True(t, names["create"])
		assert.True(t, names["delete"])
		assert.True(t, names["labels"])
		assert.True(t, names["collaborators"])
		assert.True(t, names["topics"])
		assert.True(t, names["notes"])
		assert.True(t, names["mirror-sync"])
	})
}
