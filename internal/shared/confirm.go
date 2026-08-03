package shared

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/denkhaus/forgejo-cli/internal/hint"
)

// ConfirmDestructive prompts for interactive confirmation before a destructive
// action described by label (e.g. "delete workflow run 42"). In non-interactive
// sessions it aborts to avoid accidental damage — callers gate it behind a
// --yes flag so scripts/agents can opt out. Returns nil only on an explicit "y".
func ConfirmDestructive(label string) error {
	if !hint.IsInteractive() {
		return fmt.Errorf("refusing to %s in non-interactive mode (use --yes)", label)
	}
	fmt.Fprintf(os.Stderr, "WARNING: %s? This cannot be undone. [y/N]: ", label)
	reader := bufio.NewReader(os.Stdin)
	resp, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("reading confirmation: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(resp), "y") {
		return fmt.Errorf("aborted")
	}
	return nil
}
