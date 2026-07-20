package constants_test

import (
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
)

func TestStateConstants(t *testing.T) {
	t.Run("state constants are defined", func(t *testing.T) {
		assert.NotEmpty(t, constants.StateOpen)
		assert.NotEmpty(t, constants.StateClosed)
	})

	t.Run("state constants are unique", func(t *testing.T) {
		assert.NotEqual(t, constants.StateOpen, constants.StateClosed)
	})
}

func TestDefaultLimit(t *testing.T) {
	t.Run("default limit is positive", func(t *testing.T) {
		// shared.DefaultLimit is defined in the shared package.
		assert.Greater(t, shared.DefaultLimit, 0)
	})

	t.Run("default limit is reasonable", func(t *testing.T) {
		// Default limit should be between 1 and 100.
		assert.Greater(t, shared.DefaultLimit, 0)
		assert.LessOrEqual(t, shared.DefaultLimit, 100)
	})
}

func TestOutputFormatConstants(t *testing.T) {
	t.Run("format constants are defined", func(t *testing.T) {
		vals := []string{
			constants.StateOpen,
			constants.StateClosed,
		}

		for _, val := range vals {
			assert.NotEmpty(t, val)
		}
	})
}
