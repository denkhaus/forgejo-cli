package testutil

import (
	"bytes"
	"os"
	"testing"
)

// CaptureStdout runs fn with os.Stdout redirected to a pipe and returns what
// was written. Shared by output/command tests that exercise stdout-writing
// code (consolidates the per-test os.Pipe dance; see mx-61fe70).
//
// The output-package tests still inline their own capture (~33 sites) — that
// migration is intentionally deferred to a dedicated refactor; new code uses
// this helper.
func CaptureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w

	fn()

	w.Close() //nolint:errcheck // close error on the capture pipe is not actionable
	os.Stdout = old

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		t.Fatalf("read pipe: %v", err)
	}
	return buf.String()
}
