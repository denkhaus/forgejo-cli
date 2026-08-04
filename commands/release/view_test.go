package release

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestViewCmd(t *testing.T) {
	cmd := ViewCmd()
	assert.Equal(t, "view", cmd.Name)
	assert.Equal(t, "<release-id-or-tag>", cmd.ArgsUsage)
	assert.Contains(t, cmd.Aliases, "v")

	names := flagNames(cmd)
	assert.True(t, names["repo"])
}

func TestUpdateCmd(t *testing.T) {
	cmd := UpdateCmd()
	assert.Equal(t, "update", cmd.Name)
	assert.Equal(t, "<release-id-or-tag>", cmd.ArgsUsage)
	assert.Contains(t, cmd.Aliases, "edit")

	names := flagNames(cmd)
	for _, want := range []string{"repo", "tag", "title", "note", "body", "note-file", "target", "draft", "prerelease"} {
		assert.True(t, names[want], "missing flag %s", want)
	}
}

func TestCreateCmdFlags(t *testing.T) {
	names := flagNames(CreateCmd())
	for _, want := range []string{"note", "body", "note-file"} {
		assert.True(t, names[want], "missing flag %s", want)
	}
}

func flagNames(cmd *cli.Command) map[string]bool {
	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	return names
}
