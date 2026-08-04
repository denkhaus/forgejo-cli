package shared

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestResolveContentCore(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "body.md")
	require.NoError(t, os.WriteFile(tmp, []byte("file body"), 0o644))
	emptyTmp := filepath.Join(t.TempDir(), "empty.md")
	require.NoError(t, os.WriteFile(emptyTmp, nil, 0o644))

	// /dev/null is a char device, so it stands in for a terminal stdin
	// (ModeCharDevice set) without blocking.
	devnull, err := os.Open(os.DevNull)
	require.NoError(t, err)
	defer devnull.Close()

	tests := []struct {
		name      string
		inline    string
		inlineSet bool
		path      string
		fileSet   bool
		stdin     io.Reader
		want      string
		wantErr   string
	}{
		{name: "neither set returns empty", want: ""},
		{name: "inline only", inline: "hi", inlineSet: true, want: "hi"},
		{name: "inline empty when explicitly set", inline: "", inlineSet: true, want: ""},
		{name: "file path reads content", path: tmp, fileSet: true, stdin: bytes.NewReader(nil), want: "file body"},
		{name: "empty file yields empty string", path: emptyTmp, fileSet: true, stdin: bytes.NewReader(nil), want: ""},
		{name: "dash reads from stdin reader", path: "-", fileSet: true, stdin: bytes.NewReader([]byte("piped")), want: "piped"},
		{name: "dash on terminal stdin errors without blocking", path: "-", fileSet: true, stdin: devnull, wantErr: "no input on stdin"},
		{name: "both set is a conflict", inline: "x", inlineSet: true, path: tmp, fileSet: true, wantErr: "cannot use both"},
		{name: "missing file path errors", path: "/no/such/body-file.xyz", fileSet: true, stdin: bytes.NewReader(nil), wantErr: "read --body-file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveContent("body", "body-file", tt.inline, tt.path, tt.inlineSet, tt.fileSet, tt.stdin)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestResolveContent exercises the cmd-aware wrapper through real flag
// parsing (urfave/cli v3 IsSet/String extraction).
func TestResolveContent(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "body.md")
	require.NoError(t, os.WriteFile(tmp, []byte("from file"), 0o644))

	flags := func() []cli.Flag {
		return []cli.Flag{
			&cli.StringFlag{Name: "body"},
			&cli.StringFlag{Name: "body-file"},
		}
	}

	t.Run("reads file companion", func(t *testing.T) {
		var got string
		app := &cli.Command{
			Flags: flags(),
			Action: func(_ context.Context, c *cli.Command) error {
				v, err := ResolveContent(c, "body", "body-file")
				got = v
				return err
			},
		}
		require.NoError(t, app.Run(context.Background(), []string{"issue", "--body-file", tmp}))
		assert.Equal(t, "from file", got)
	})

	t.Run("neither set returns empty", func(t *testing.T) {
		var got string
		app := &cli.Command{
			Flags: flags(),
			Action: func(_ context.Context, c *cli.Command) error {
				v, err := ResolveContent(c, "body", "body-file")
				got = v
				return err
			},
		}
		require.NoError(t, app.Run(context.Background(), []string{"issue"}))
		assert.Equal(t, "", got)
	})

	t.Run("conflict errors", func(t *testing.T) {
		app := &cli.Command{
			Flags: flags(),
			Action: func(_ context.Context, c *cli.Command) error {
				_, err := ResolveContent(c, "body", "body-file")
				return err
			},
		}
		err := app.Run(context.Background(), []string{"issue", "--body", "x", "--body-file", tmp})
		require.Error(t, err)
		assert.ErrorContains(t, err, "cannot use both")
	})
}
