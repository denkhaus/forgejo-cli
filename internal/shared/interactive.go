package shared

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// Prompt prints the prompt to w and reads a single trimmed line from r.
// It is split out from command actions so it can be tested with in-memory
// readers/writers instead of the real stdin/stdout.
func Prompt(r io.Reader, w io.Writer, prompt string) (string, error) {
	if w != nil {
		//nolint:forbidigo,errcheck // prompt output to the provided writer
		if _, err := fmt.Fprint(w, prompt); err != nil {
			return "", err
		}
	}
	reader := bufio.NewReader(r)
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}
