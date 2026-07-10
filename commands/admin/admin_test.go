package admin

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAdminCommand(t *testing.T) {
	cmd := Command()
	assert.Equal(t, "admin", cmd.Name)
	assert.Equal(t, "Administrator operations (requires an admin token)", cmd.Usage)
	assert.Len(t, cmd.Commands, 2)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	assert.True(t, names["cron-list"])
	assert.True(t, names["cron-run"])
}
