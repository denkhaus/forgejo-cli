package shared_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
)

func TestPrompt(t *testing.T) {
	t.Run("reads and trims a line", func(t *testing.T) {
		in := strings.NewReader("  my title  \n")
		var out bytes.Buffer
		got, err := shared.Prompt(in, &out, "Title: ")
		assert.NoError(t, err)
		assert.Equal(t, "my title", got)
		assert.Contains(t, out.String(), "Title: ")
	})

	t.Run("returns empty on EOF without data", func(t *testing.T) {
		in := strings.NewReader("")
		var out bytes.Buffer
		_, err := shared.Prompt(in, &out, "Q: ")
		assert.Error(t, err)
	})
}
