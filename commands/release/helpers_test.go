package release

import (
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/require"
)

func TestDefaultRelease(t *testing.T) {
	t.Run("creates valid release fixture", func(t *testing.T) {
		release := defaultRelease(1, "v1.0.0")
		require.Equal(t, int64(1), release.ID)
		require.Equal(t, "v1.0.0", release.TagName)
		require.NotNil(t, release.Author)
	})
}

// Test shared parsing functions used in the package
func TestSharedParseIndexUsed(t *testing.T) {
	t.Run("ParseIndex handles valid numbers", func(t *testing.T) {
		id, err := shared.ParseIndex("42")
		require.NoError(t, err)
		require.Equal(t, int64(42), id)
	})

	t.Run("ParseIndex rejects invalid input", func(t *testing.T) {
		_, err := shared.ParseIndex("not-a-number")
		require.Error(t, err)
	})
}

// Benchmark for defaultRelease
func BenchmarkDefaultRelease(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = defaultRelease(int64(i), "v1.0.0")
	}
}
