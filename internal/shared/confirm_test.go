package shared

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// ConfirmDestructive's interactive path reads stdin and is not exercised here;
// tests always run non-interactively (no TTY), so the guard is the testable part.
func TestConfirmDestructive_NonInteractiveRefuses(t *testing.T) {
	err := ConfirmDestructive("delete widget")
	require.Error(t, err)
	require.Contains(t, err.Error(), "non-interactive")
	require.Contains(t, err.Error(), "--yes")
}
