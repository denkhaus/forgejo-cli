package shared

import (
	"fmt"
	"io"
	"os"

	"github.com/urfave/cli/v3"
)

// ResolveContent resolves a long-text content field from either its inline
// flag or its file-companion flag (e.g. --body / --body-file). The two sources
// are mutually exclusive: setting both is an error. When the file flag's value
// is "-", content is read from stdin (a terminal stdin is rejected so the call
// never blocks). When neither flag is set the empty string is returned — the
// field stays optional; the caller decides whether a value is required.
//
//	body, err := shared.ResolveContent(cmd, "body", "body-file")
//
// See ADR 0012 for the full content resolution ladder.
func ResolveContent(cmd *cli.Command, inlineName, fileFlagName string) (string, error) {
	return resolveContent(
		inlineName, fileFlagName,
		cmd.String(inlineName), cmd.String(fileFlagName),
		cmd.IsSet(inlineName), cmd.IsSet(fileFlagName),
		os.Stdin,
	)
}

// resolveContent is the testable core of ResolveContent: it takes the flag
// names (for error messages), the resolved values and their IsSet state, and
// the reader used when path is "-".
func resolveContent(inlineName, fileFlagName, inline, path string, inlineSet, fileSet bool, stdin io.Reader) (string, error) {
	if inlineSet && fileSet {
		return "", fmt.Errorf("cannot use both --%s and --%s", inlineName, fileFlagName)
	}
	if !fileSet {
		return inline, nil
	}
	if path == "-" {
		return readStdin(fileFlagName, stdin)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read --%s %q: %w", fileFlagName, path, err)
	}
	return string(b), nil
}

// readStdin reads all of stdin for the "-" file flag. A terminal stdin is
// rejected so the call fails fast instead of blocking on user input.
func readStdin(fileFlagName string, stdin io.Reader) (string, error) {
	if f, ok := stdin.(*os.File); ok {
		if stat, err := f.Stat(); err == nil && (stat.Mode()&os.ModeCharDevice) != 0 {
			return "", fmt.Errorf("--%s -: no input on stdin (pipe content or pass a file path)", fileFlagName)
		}
	}
	b, err := io.ReadAll(stdin)
	if err != nil {
		return "", fmt.Errorf("read --%s -: %w", fileFlagName, err)
	}
	return string(b), nil
}
