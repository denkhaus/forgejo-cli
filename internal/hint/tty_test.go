package hint

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsInteractive(t *testing.T) {
	// This test runs in a test environment where stdout is piped
	// So it should return false
	result := IsInteractive()
	assert.False(t, result, "In test environment, stdout is piped so IsInteractive should be false")
}
