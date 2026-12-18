package shared_test

import (
	"context"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

// parseLabelAction runs args through a bare `label` command that carries the
// real action flags, then hands the parsed command to shared.ParseLabelAction.
func parseLabelAction(t *testing.T, args ...string) (*shared.LabelAction, error) {
	t.Helper()
	cmd := &cli.Command{
		Name:   "label",
		Flags:  shared.LabelFlags(),
		Action: func(context.Context, *cli.Command) error { return nil },
	}
	require.NoError(t, cmd.Run(context.Background(), append([]string{"label"}, args...)))
	return shared.ParseLabelAction(cmd)
}

// TestParseLabelAction guards the flag rules of issue/pr `label` (#160): the
// five action flags must describe exactly one operation that does not
// contradict itself. Everything here fails before any service is involved.
func TestParseLabelAction(t *testing.T) {
	t.Run("accepts each well-formed operation", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
			want shared.LabelActionKind
		}{
			{"set", []string{"42", "--set", "bug"}, shared.LabelActionSet},
			{"add and remove", []string{"42", "--add", "bug", "--remove", "wontfix"}, shared.LabelActionBatch},
			{"remove only", []string{"42", "--remove", "wontfix"}, shared.LabelActionBatch},
			{"transition", []string{"42", "--from", "ready", "--to", "in-review"}, shared.LabelActionTransition},
			{"transition with extra add and remove", []string{"42", "--from", "ready", "--to", "in-review", "--add", "bug", "--remove", "wontfix"}, shared.LabelActionTransition},
			{"redundant extras are no contradiction", []string{"42", "--from", "ready", "--to", "in-review", "--add", "in-review", "--remove", "ready"}, shared.LabelActionTransition},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				action, err := parseLabelAction(t, tc.args...)
				require.NoError(t, err)
				assert.Equal(t, tc.want, action.Kind)
			})
		}
	})

	t.Run("keeps the list flags raw and trims the transition flags", func(t *testing.T) {
		action, err := parseLabelAction(t, "42", "--from", " ready ", "--to", " in-review ", "--add", " bug ,wontfix", "--remove", " enhancement ")
		require.NoError(t, err)
		assert.Equal(t, "ready", action.From)
		assert.Equal(t, "in-review", action.To)
		assert.Equal(t, " bug ,wontfix", action.Add)
		assert.Equal(t, " enhancement ", action.Remove)
	})

	t.Run("rejects empty and contradictory combinations", func(t *testing.T) {
		cases := []struct {
			name    string
			args    []string
			wantErr string
		}{
			{"--to without --from", []string{"42", "--to", "in-review"}, "--from is required when using --to"},
			{"--from without --to", []string{"42", "--from", "ready"}, "--to is required when using --from"},
			{"whitespace-only --from counts as unset", []string{"42", "--from", "   ", "--to", "in-review"}, "--from is required when using --to"},
			{"whitespace-only --to counts as unset", []string{"42", "--from", "ready", "--to", "  "}, "--to is required when using --from"},
			{"--to next to --add is not dropped silently", []string{"42", "--to", "in-review", "--add", "bug"}, "--from is required when using --to"},
			{"--add naming --from", []string{"42", "--from", "ready", "--to", "in-review", "--add", "bug,READY"}, "--add must not contain the --from label \"ready\""},
			{"--remove naming --to", []string{"42", "--from", "ready", "--to", "in-review", "--remove", "In-Review"}, "--remove must not contain the --to label \"in-review\""},
			{"--set next to --add", []string{"42", "--set", "bug", "--add", "wontfix"}, "cannot use --set together with --add"},
			{"--set next to every other action flag", []string{"42", "--set", "bug", "--to", "d", "--remove", "b", "--from", "c", "--add", "a"}, "cannot use --set together with --add, --remove, --from, --to"},
			{"no action flag", []string{"42"}, "no label action specified"},
			{"whitespace-only --add is no action", []string{"42", "--add", "  "}, "no label action specified"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				action, err := parseLabelAction(t, tc.args...)
				require.ErrorContains(t, err, tc.wantErr)
				assert.Nil(t, action)
			})
		}
	})
}

func TestLabelFlags(t *testing.T) {
	names := make([]string, 0, 6)
	for _, f := range shared.LabelFlags() {
		names = append(names, f.Names()[0])
	}
	assert.Equal(t, []string{"repo", "add", "remove", "set", "from", "to"}, names)
}
