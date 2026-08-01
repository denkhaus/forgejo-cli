// Package testutil holds shared test helpers used across command test suites.
//
// These are label-fixture helpers factored out of commands/{issue,pr}/label_test.go
// (#92) so the two suites stay in lockstep instead of drifting verbatim copies.
// It is a regular (non-_test) package so it can be imported by _test.go files in
// other packages; nothing in the production binary imports it.
package testutil

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"go.uber.org/mock/gomock"
)

// Lbl is a tiny constructor that keeps label fixtures readable.
func Lbl(id int64, name string) *models.Label { return &models.Label{ID: id, Name: name} }

// Lbls wraps the given labels into a slice.
func Lbls(ls ...*models.Label) []*models.Label { return ls }

// CaptureReported records the error handed to PrintError and returns an accessor.
// Label failures surface their message via PrintError, not the returned error
// (which is cli.Exit("", 1)), so tests assert on the reported error.
func CaptureReported(t *testing.T, out *mocks.MockOutputService) func() error {
	t.Helper()
	var reported error
	out.EXPECT().PrintError(gomock.Any()).Do(func(e error) { reported = e }).Return(nil)
	return func() error { return reported }
}

// ToInt64s pulls the []any from IssueLabelsOption.Labels back to []int64 for assertions.
func ToInt64s(vals []any) []int64 {
	out := make([]int64, 0, len(vals))
	for _, a := range vals {
		if id, ok := a.(int64); ok {
			out = append(out, id)
		}
	}
	return out
}
