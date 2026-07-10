package pr

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInspectCmds(t *testing.T) {
	t.Run("commits definition", func(t *testing.T) {
		cmd := CommitsCmd()
		assert.Equal(t, "commits", cmd.Name)
		assert.Equal(t, "List commits in a pull request", cmd.Usage)
		assert.Equal(t, "<pr-number>", cmd.ArgsUsage)
	})

	t.Run("files definition", func(t *testing.T) {
		cmd := FilesCmd()
		assert.Equal(t, "files", cmd.Name)
		assert.Equal(t, "List changed files in a pull request", cmd.Usage)
		assert.Equal(t, "<pr-number>", cmd.ArgsUsage)
	})

	t.Run("reviews definition", func(t *testing.T) {
		cmd := ReviewsCmd()
		assert.Equal(t, "reviews", cmd.Name)
		assert.Equal(t, "List reviews on a pull request", cmd.Usage)
		assert.Equal(t, "<pr-number>", cmd.ArgsUsage)
	})

	t.Run("share common list flags", func(t *testing.T) {
		flags := prListFlags()
		names := map[string]bool{}
		for _, f := range flags {
			for _, n := range f.Names() {
				names[n] = true
			}
		}
		assert.True(t, names["repo"])
		assert.True(t, names["output"])
		assert.True(t, names["limit"])
		assert.True(t, names["page"])
	})
}
