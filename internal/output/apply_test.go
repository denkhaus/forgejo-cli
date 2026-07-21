package output

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestApplyOutput(t *testing.T) {
	t.Run("sets format and fields from flags", func(t *testing.T) {
		cmd := &cli.Command{Flags: []cli.Flag{
			&cli.StringFlag{Name: "output", Value: "table"},
			&cli.StringFlag{Name: "fields", Value: "id,title"},
			&cli.StringFlag{Name: "color", Value: "auto"},
		}}
		p := &outputImpl{}
		ApplyOutput(cmd, p)
		assert.Equal(t, FormatTable, p.format)
		assert.Equal(t, []string{"id", "title"}, p.fields)
	})

	t.Run("empty fields yields empty slice", func(t *testing.T) {
		cmd := &cli.Command{Flags: []cli.Flag{
			&cli.StringFlag{Name: "output", Value: "json"},
		}}
		p := &outputImpl{}
		ApplyOutput(cmd, p)
		assert.Equal(t, FormatJSON, p.format)
		assert.Empty(t, p.fields)
	})

	t.Run("color not explicitly set leaves colorMode unchanged", func(t *testing.T) {
		cmd := &cli.Command{Flags: []cli.Flag{
			&cli.StringFlag{Name: "output", Value: "json"},
			&cli.StringFlag{Name: "color", Value: "auto"},
		}}
		p := &outputImpl{}
		ApplyOutput(cmd, p)
		// color flag present with a default Value but not IsSet (no --color on the
		// command line) → SetColorMode is not called, colorMode stays empty.
		assert.Empty(t, p.colorMode)
	})
}

// TestApplyOutput_ColorSet exercises the positive --color path: when --color is
// actually passed (IsSet=true), SetColorMode is invoked. Requires running the
// command so the flag is marked set — the gap flagged in the #84 review.
func TestApplyOutput_ColorSet(t *testing.T) {
	out := &outputImpl{}
	cmd := &cli.Command{
		Name: "test",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "output", Value: "json"},
			&cli.StringFlag{Name: "fields"},
			&cli.StringFlag{Name: "color", Value: "auto"},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			ApplyOutput(c, out)
			return nil
		},
	}
	require.NoError(t, cmd.Run(context.Background(), []string{"test", "--color", "never"}))
	assert.Equal(t, "never", out.colorMode)
}
