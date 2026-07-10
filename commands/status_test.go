package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatusCmd(t *testing.T) {
	cmd := StatusCmd()
	assert.Equal(t, "status", cmd.Name)
	assert.Equal(t, "Show authentication and connection status", cmd.Usage)
}
