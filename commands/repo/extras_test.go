package repo

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCollaboratorsCmd(t *testing.T) {
	cmd := CollaboratorsCmd()
	assert.Equal(t, "collaborators", cmd.Name)
	assert.Len(t, cmd.Commands, 3)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["list"])
	assert.True(t, names["add"])
	assert.True(t, names["remove"])
}

func TestTopicsCmd(t *testing.T) {
	cmd := TopicsCmd()
	assert.Equal(t, "topics", cmd.Name)
	assert.Len(t, cmd.Commands, 4)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["list"])
	assert.True(t, names["add"])
	assert.True(t, names["remove"])
	assert.True(t, names["set"])
}

func TestNotesCmd(t *testing.T) {
	cmd := NotesCmd()
	assert.Equal(t, "notes", cmd.Name)
	assert.Len(t, cmd.Commands, 2)
}
