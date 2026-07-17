package shared

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v3"
)

func TestLevenshtein(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"", "abc", 3},
		{"abc", "", 3},
		{"kitten", "sitting", 3},
		{"same", "same", 0},
		{"flaw", "lawn", 2},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, levenshtein(tt.a, tt.b))
	}
}

func TestSuggestFlag(t *testing.T) {
	defined := []string{"template", "title", "state", "labels"}

	assert.Equal(t, "template", SuggestFlag("tplate", defined))
	assert.Equal(t, "title", SuggestFlag("titel", defined))
	assert.Equal(t, "", SuggestFlag("xyzzy", defined)) // too far from all
	assert.Equal(t, "", SuggestFlag("", defined))      // empty typed
	assert.Equal(t, "", SuggestFlag("title", nil))     // no defined set
}

func TestUsageSnippet(t *testing.T) {
	t.Run("with flags", func(t *testing.T) {
		cmd := &cli.Command{
			Name:  "list",
			Flags: []cli.Flag{&cli.StringFlag{Name: "repo"}},
		}
		snippet := UsageSnippet(cmd)
		assert.Contains(t, snippet, "forgejo list")
		assert.Contains(t, snippet, "--repo")
	})

	t.Run("without flags falls back to help", func(t *testing.T) {
		cmd := &cli.Command{Name: "status"}
		snippet := UsageSnippet(cmd)
		assert.Contains(t, snippet, "forgejo status --help")
	})

	t.Run("nil command returns empty", func(t *testing.T) {
		assert.Equal(t, "", UsageSnippet(nil))
	})
}

func TestExitWithHint(t *testing.T) {
	t.Run("nil error returns nil", func(t *testing.T) {
		cmd := &cli.Command{Name: "list"}
		assert.NoError(t, ExitWithHint(nil, cmd))
	})

	t.Run("wraps error with hint", func(t *testing.T) {
		cmd := &cli.Command{
			Name:  "create",
			Flags: []cli.Flag{&cli.StringFlag{Name: "title"}},
		}
		err := ExitWithHint(assertError("boom"), cmd)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "boom")
		assert.Contains(t, err.Error(), "Hint:")
	})
}

type assertErr string

func (a assertErr) Error() string { return string(a) }

func assertError(s string) error { return assertErr(s) }

func TestSuggestValue(t *testing.T) {
	tests := []struct {
		name    string
		typed   string
		allowed []string
		want    string
	}{
		{
			name:    "exact match",
			typed:   "open",
			allowed: []string{"open", "closed", "merged"},
			want:    "open",
		},
		{
			name:    "close match (one letter off)",
			typed:   "opn",
			allowed: []string{"open", "closed", "merged"},
			want:    "open",
		},
		{
			name:    "case insensitive match",
			typed:   "OPEN",
			allowed: []string{"open", "closed"},
			want:    "open",
		},
		{
			name:    "no close match",
			typed:   "xyz",
			allowed: []string{"open", "closed", "merged"},
			want:    "",
		},
		{
			name:    "empty typed",
			typed:   "",
			allowed: []string{"open", "closed"},
			want:    "",
		},
		{
			name:    "empty allowed",
			typed:   "open",
			allowed: []string{},
			want:    "",
		},
		{
			name:    "nil allowed",
			typed:   "open",
			allowed: nil,
			want:    "",
		},
		{
			name:    "merge style suggestions",
			typed:   "merg",
			allowed: []string{"merge", "rebase", "squash"},
			want:    "merge",
		},
		{
			name:    "state suggestions",
			typed:   "opne",
			allowed: []string{"open", "closed"},
			want:    "open",
		},
		{
			name:    "too far off",
			typed:   "abcdefg",
			allowed: []string{"open", "closed"},
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SuggestValue(tt.typed, tt.allowed)
			assert.Equal(t, tt.want, got)
		})
	}
}
