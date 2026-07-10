package commands

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestFlagSuggestion(t *testing.T) {
	cmd := &cli.Command{
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "repo"},
			&cli.StringFlag{Name: "title"},
		},
	}

	assert.Equal(t, "--repo", flagSuggestion(cli.Exit("flag provided but not defined: -rep", 1), cmd))
	assert.Equal(t, "--title", flagSuggestion(cli.Exit("flag provided but not defined: -titu", 1), cmd))

	// No close match yields no suggestion.
	assert.Empty(t, flagSuggestion(cli.Exit("flag provided but not defined: -zzz", 1), cmd))

	// Unrelated errors yield no suggestion.
	assert.Empty(t, flagSuggestion(cli.Exit("repository is required", 1), cmd))
	assert.Empty(t, flagSuggestion(nil, cmd))
}

func TestApplyUsageHints(t *testing.T) {
	root := &cli.Command{
		Name: "forgejo",
		Commands: []*cli.Command{
			{Name: "issue", Commands: []*cli.Command{{Name: "view"}}},
		},
	}

	applyUsageHints(root)

	assert.True(t, root.Suggest)
	assert.NotNil(t, root.OnUsageError)
	assert.NotNil(t, root.Commands[0].OnUsageError, "handler must propagate to subcommands")
	assert.NotNil(t, root.Commands[0].Commands[0].OnUsageError, "handler must propagate to nested subcommands")
}
