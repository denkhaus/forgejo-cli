package commands

import (
	"testing"

	"runtime/debug"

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

func TestModuleVersion(t *testing.T) {
	v, ok := moduleVersion()
	assert.False(t, ok, "test binaries carry (devel), not a release version")
	assert.Empty(t, v)

	// A concrete embedded version is reported; placeholder forms are not.
	for _, tc := range []struct {
		main   string
		want   string
		wantOK bool
	}{
		{main: "v0.2.0", want: "v0.2.0", wantOK: true},
		{main: "(devel)", want: "", wantOK: false},
		{main: "", want: "", wantOK: false},
	} {
		info := &debug.BuildInfo{Main: debug.Module{Version: tc.main}}
		got, ok := moduleVersionFrom(info)
		assert.Equal(t, tc.wantOK, ok, "main version %q", tc.main)
		assert.Equal(t, tc.want, got, "main version %q", tc.main)
	}
}
