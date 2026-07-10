package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVersionCmd(t *testing.T) {
	cmd := VersionCmd()
	assert.Equal(t, "version", cmd.Name)
	assert.Equal(t, []string{"v"}, cmd.Aliases)
	assert.Equal(t, "Show the forgejo-cli version", cmd.Usage)
}
