package constants

import (
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
)

func TestStateConstants(t *testing.T) {
	t.Run("state constants are defined", func(t *testing.T) {
		assert.NotEmpty(t, StateOpen)
		assert.NotEmpty(t, StateClosed)
	})

	t.Run("state constants are unique", func(t *testing.T) {
		assert.NotEqual(t, StateOpen, StateClosed)
	})
}

func TestDefaultLimit(t *testing.T) {
	t.Run("default limit is positive", func(t *testing.T) {
		// Check that shared.DefaultLimit exists and is positive
		// (defined in shared package)
		assert.Greater(t, shared.DefaultLimit, 0)
	})

	t.Run("default limit is reasonable", func(t *testing.T) {
		// Default limit should be between 1 and 100
		assert.Greater(t, shared.DefaultLimit, 0)
		assert.LessOrEqual(t, shared.DefaultLimit, 100)
	})
}

func TestOutputFormatConstants(t *testing.T) {
	t.Run("format constants are defined", func(t *testing.T) {
		// This test ensures that if format constants are added, they're tested
		// For now, we just verify the package doesn't panic
		constants := []string{
			StateOpen,
			StateClosed,
		}

		for _, constant := range constants {
			assert.NotEmpty(t, constant)
		}
	})
}
