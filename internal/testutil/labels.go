// Package testutil holds shared test helpers used across command test suites.
//
// These are label-fixture helpers factored out of commands/{issue,pr}/label_test.go
// (#92) so the two suites stay in lockstep instead of drifting verbatim copies.
// It is a regular (non-_test) package so it can be imported by _test.go files in
// other packages; nothing in the production binary imports it.
package testutil

import (
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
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

// FetchIssueLabels adapts a mock ForgejoService into the fetchLabels closure
// the shared label helpers expect (issue flavor: GetIssue().Labels), so tests
// express a label fetch as an expected GetIssue call.
func FetchIssueLabels(svc *mocks.MockForgejoService) func(int64) ([]*models.Label, error) {
	return func(index int64) ([]*models.Label, error) {
		iss, err := svc.GetIssue("owner", "repo", index)
		if err != nil {
			return nil, err
		}
		return iss.Labels, nil
	}
}

// LabelActionCase is one action-flag combination of an issue/pr `label` call.
type LabelActionCase struct {
	Name    string
	Args    []string
	WantErr string
}

// Action flag names of the issue/pr `label` command, as passed on the command
// line, and the fixture labels the shared cases use. testutil is a regular
// package, so goconst applies to it (ADR 0002).
const (
	labelFlagAdd    = "--add"
	labelFlagRemove = "--remove"
	labelFlagSet    = "--set"
	labelFlagFrom   = "--from"
	labelFlagTo     = "--to"

	labelInReview     = "in-review"
	labelReadyToMerge = "ready-to-merge"
)

// InvalidLabelActions lists the flag combinations that issue and pr `label`
// must both reject before any service call, with the message they exit 1
// with. Shared so the two command suites stay in lockstep (#160).
func InvalidLabelActions() []LabelActionCase {
	return []LabelActionCase{
		{"--to without --from", []string{labelFlagTo, labelReadyToMerge}, "--from is required when using --to"},
		{"--from without --to", []string{labelFlagFrom, labelInReview}, "--to is required when using --from"},
		{"whitespace-only --from counts as unset", []string{labelFlagFrom, "  ", labelFlagTo, labelReadyToMerge}, "--from is required when using --to"},
		{"--add naming --from", []string{labelFlagFrom, labelInReview, labelFlagTo, labelReadyToMerge, labelFlagAdd, "bug,IN-REVIEW"}, "--add must not contain the --from label \"in-review\""},
		{"--remove naming --to", []string{labelFlagFrom, labelInReview, labelFlagTo, labelReadyToMerge, labelFlagRemove, "Ready-To-Merge"}, "--remove must not contain the --to label \"ready-to-merge\""},
		{"--set next to --add", []string{labelFlagSet, "bug", labelFlagAdd, "wontfix"}, "cannot use --set together with --add"},
		{"--set next to --from/--to", []string{labelFlagSet, "bug", labelFlagFrom, labelInReview, labelFlagTo, labelReadyToMerge}, "cannot use --set together with --from, --to"},
		{"no action flag", nil, "no label action specified"},
	}
}
