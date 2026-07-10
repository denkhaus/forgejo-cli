package shared_test

import (
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
)

func TestToAny(t *testing.T) {
	t.Run("converts string slice", func(t *testing.T) {
		result := shared.ToAny([]string{"bug", "enhancement"})
		assert.Len(t, result, 2)
		assert.Equal(t, "bug", result[0])
		assert.Equal(t, "enhancement", result[1])
	})

	t.Run("converts int slice (generic)", func(t *testing.T) {
		result := shared.ToAny([]int{1, 2, 3})
		assert.Len(t, result, 3)
		assert.Equal(t, 1, result[0])
		assert.Equal(t, 3, result[2])
	})

	t.Run("preserves element types", func(t *testing.T) {
		input := []string{"a", "b", "c"}
		result := shared.ToAny(input)
		for i, item := range result {
			s, ok := item.(string)
			assert.True(t, ok, "expected string at index %d, got %T", i, item)
			assert.Equal(t, input[i], s)
		}
	})

	t.Run("handles empty and nil", func(t *testing.T) {
		assert.Len(t, shared.ToAny([]string{}), 0)
		assert.Len(t, shared.ToAny[int](nil), 0)
	})
}
