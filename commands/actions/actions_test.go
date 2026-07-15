package actions

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestActionsCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "actions", cmd.Name)
	assert.Len(t, cmd.Commands, 5)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["secret-list"])
	assert.True(t, names["secret-set"])
	assert.True(t, names["secret-delete"])
	assert.True(t, names["runs"])
	assert.True(t, names["runners"])

	// runs subgroup exposes list + view
	var runs *cli.Command
	for _, sub := range cmd.Commands {
		if sub.Name == "runs" {
			runs = sub
		}
	}
	assert.NotNil(t, runs)
	runSub := map[string]bool{}
	for _, sub := range runs.Commands {
		runSub[sub.Name] = true
	}
	assert.True(t, runSub["list"])
	assert.True(t, runSub["view"])

	// runners subgroup exposes list + view + delete + registration-token (#46)
	var runners *cli.Command
	for _, sub := range cmd.Commands {
		if sub.Name == "runners" {
			runners = sub
		}
	}
	assert.NotNil(t, runners)
	runnerSub := map[string]bool{}
	for _, sub := range runners.Commands {
		runnerSub[sub.Name] = true
	}
	assert.True(t, runnerSub["list"])
	assert.True(t, runnerSub["view"])
	assert.True(t, runnerSub["delete"])
	assert.True(t, runnerSub["registration-token"])
}
