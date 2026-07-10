package pr

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestUpdateCmd(t *testing.T) {
	cmd := UpdateCmd()
	assert.Equal(t, "update", cmd.Name)
	assert.Equal(t, []string{"edit"}, cmd.Aliases)
	assert.Equal(t, "<pr-number>", cmd.ArgsUsage)

	flagNames := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			flagNames[n] = true
		}
	}
	assert.True(t, flagNames["repo"])
	assert.True(t, flagNames["title"])
	assert.True(t, flagNames["body"])
	assert.True(t, flagNames["state"])
}

func TestPageListOptions(t *testing.T) {
	app := &cli.Command{
		Flags: []cli.Flag{
			&cli.IntFlag{Name: "page", Value: 2},
			&cli.IntFlag{Name: "limit", Value: 25},
		},
		Action: func(_ context.Context, cmd *cli.Command) error {
			opts := pageListOptions(cmd)
			assert.Equal(t, 2, opts.Page)
			assert.Equal(t, 25, opts.PageSize)
			return nil
		},
	}
	err := app.Run(context.Background(), []string{"pr"})
	assert.NoError(t, err)
}
