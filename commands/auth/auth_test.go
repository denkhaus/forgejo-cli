package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoginCmd(t *testing.T) {
	cmd := LoginCmd()
	assert.Equal(t, "login", cmd.Name)
	assert.Equal(t, "Authenticate with a Forgejo server", cmd.Usage)

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["url"])
	assert.True(t, names["token"])
}

func TestLogoutCmd(t *testing.T) {
	cmd := LogoutCmd()
	assert.Equal(t, "logout", cmd.Name)
	assert.Equal(t, "Remove stored authentication credentials", cmd.Usage)

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["purge"])
}
