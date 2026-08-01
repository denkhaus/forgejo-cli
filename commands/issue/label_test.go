package issue

import (
	"strings"
	"testing"
	"time"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// lbl and lbls are tiny constructors that keep label fixtures readable.
func lbl(id int64, name string) *models.Label  { return &models.Label{ID: id, Name: name} }
func lbls(ls ...*models.Label) []*models.Label { return ls }

// captureReported records the error handed to PrintError and returns an accessor.
// Label failures surface their message via PrintError, not the returned error
// (which is cli.Exit("", 1)), so tests assert on the reported error.
func captureReported(t *testing.T, out *mocks.MockOutputService) func() error {
	t.Helper()
	var reported error
	out.EXPECT().PrintError(gomock.Any()).Do(func(e error) { reported = e }).Return(nil)
	return func() error { return reported }
}

func TestParseIndexes(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		expected    []int64
		expectError bool
		errContains string // when set, the error message must contain it (#93)
	}{
		{name: "single issue number", args: []string{"42"}, expected: []int64{42}},
		{name: "multiple issue numbers", args: []string{"1", "2", "3"}, expected: []int64{1, 2, 3}},
		{name: "comma-separated not supported (args are pre-split)", args: []string{"1,2,3"}, expected: nil, expectError: true, errContains: "invalid issue number"},
		{name: "invalid issue number", args: []string{"abc"}, expected: nil, expectError: true, errContains: "invalid issue number"},
		{name: "empty args error (at least one required, #93)", args: []string{}, expectError: true, errContains: "at least one issue number is required"},
		{name: "large issue number", args: []string{"9223372036854775807"}, expected: []int64{9223372036854775807}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseIndexes(tt.args)
			if tt.expectError {
				require.Error(t, err)
				if tt.errContains != "" {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

// --- performSetLabels (--set) ---

func TestPerformSetLabels(t *testing.T) {
	t.Run("resolves names to IDs and sets on each issue", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).
			Return(lbls(lbl(1, "bug"), lbl(2, "enhancement")), nil)
		gotIDs := make([][]int64, 0)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, o models.IssueLabelsOption) ([]*models.Label, error) {
				gotIDs = append(gotIDs, toInt64s(o.Labels))
				return lbls(lbl(1, "bug"), lbl(2, "enhancement")), nil
			})
		out.EXPECT().Print(gomock.Any()).Return(nil)

		err := performSetLabels(nil, []int64{42}, "owner", "repo", []string{"bug", "enhancement"}, svc, out)
		assert.NoError(t, err)
		require.Len(t, gotIDs, 1)
		assert.Equal(t, []int64{1, 2}, gotIDs[0]) // names resolved to IDs, not passed as names
	})

	t.Run("sets same resolved IDs on multiple issues", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(lbls(lbl(1, "bug")), nil)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(1), gomock.Any()).Return(lbls(lbl(1, "bug")), nil)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(2), gomock.Any()).Return(lbls(lbl(1, "bug")), nil)
		out.EXPECT().Print(gomock.Any()).Return(nil)

		err := performSetLabels(nil, []int64{1, 2}, "owner", "repo", []string{"bug"}, svc, out)
		assert.NoError(t, err)
	})

	t.Run("propagates ReplaceIssueLabels error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(lbls(lbl(1, "bug")), nil)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).Return(nil, assert.AnError)
		out.EXPECT().PrintError(assert.AnError).Return(nil)

		err := performSetLabels(nil, []int64{42}, "owner", "repo", []string{"bug"}, svc, out)
		assert.Error(t, err)
	})

	t.Run("leaves Updated zero (server stamps it; #37)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(lbls(lbl(1, "bug")), nil)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, o models.IssueLabelsOption) ([]*models.Label, error) {
				assert.True(t, time.Time(o.Updated).IsZero())
				return lbls(lbl(1, "bug")), nil
			})
		out.EXPECT().Print(gomock.Any()).Return(nil)

		assert.NoError(t, performSetLabels(nil, []int64{42}, "owner", "repo", []string{"bug"}, svc, out))
	})
}

// TestPerformSetLabels_Validation guards #69: unknown label names hard-fail,
// listing every offender, BEFORE any issue is mutated (no ReplaceIssueLabels).
func TestPerformSetLabels_Validation(t *testing.T) {
	t.Run("unknown name hard-fails before any mutation", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(lbls(lbl(1, "bug")), nil)
		// ReplaceIssueLabels is intentionally NOT expected: validation must abort first.
		reported := captureReported(t, out)

		err := performSetLabels(nil, []int64{42}, "owner", "repo", []string{"ghost"}, svc, out)
		require.Error(t, err)
		require.Error(t, reported())
		assert.Contains(t, reported().Error(), "ghost")
	})

	t.Run("reports ALL unknown names, not just the first", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).
			Return(lbls(lbl(1, "bug"), lbl(2, "enhancement")), nil)
		reported := captureReported(t, out)

		err := performSetLabels(nil, []int64{42}, "owner", "repo", []string{"bug", "ghost", "phantom"}, svc, out)
		require.Error(t, err)
		assert.Contains(t, reported().Error(), "ghost")
		assert.Contains(t, reported().Error(), "phantom")
	})

	t.Run("numeric refs pass through without repo lookup beyond one fetch", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		// A numeric ID is applied as-is even if absent from the repo label list.
		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(lbls(), nil)
		gotIDs := make([][]int64, 0)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, o models.IssueLabelsOption) ([]*models.Label, error) {
				gotIDs = append(gotIDs, toInt64s(o.Labels))
				return lbls(lbl(7, "x")), nil
			})
		out.EXPECT().Print(gomock.Any()).Return(nil)

		err := performSetLabels(nil, []int64{42}, "owner", "repo", []string{"7"}, svc, out)
		assert.NoError(t, err)
		require.Len(t, gotIDs, 1)
		assert.Equal(t, []int64{7}, gotIDs[0])
	})
}

// --- performBatchLabels (--add / --remove) ---

func TestPerformBatchLabels(t *testing.T) {
	t.Run("add resolves names to IDs", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).
			Return(lbls(lbl(1, "bug"), lbl(2, "enhancement")), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: lbls(lbl(1, "bug"))}, nil)
		gotIDs := make([][]int64, 0)
		svc.EXPECT().AddIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, o models.IssueLabelsOption) ([]*models.Label, error) {
				gotIDs = append(gotIDs, toInt64s(o.Labels))
				return lbls(lbl(1, "bug"), lbl(2, "enhancement")), nil
			})
		out.EXPECT().Print(gomock.Any()).Return(nil)

		err := performBatchLabels(nil, []int64{42}, "owner", "repo", "enhancement", "", svc, out)
		assert.NoError(t, err)
		require.Len(t, gotIDs, 1)
		assert.Equal(t, []int64{2}, gotIDs[0]) // only the new ID is sent (AddIssueLabels unions)
	})

	t.Run("remove resolves from current labels via shared resolver", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: lbls(lbl(1, "bug"), lbl(2, "wontfix"))}, nil)
		svc.EXPECT().RemoveIssueLabel("owner", "repo", int64(42), int64(2)).Return(nil)
		out.EXPECT().Print(gomock.Any()).Return(nil)

		// No add → no ListRepoLabels validation call.
		err := performBatchLabels(nil, []int64{42}, "owner", "repo", "", "wontfix", svc, out)
		assert.NoError(t, err)
	})

	t.Run("batch add and remove", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).
			Return(lbls(lbl(1, "bug"), lbl(2, "wontfix"), lbl(3, "enhancement")), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: lbls(lbl(1, "bug"), lbl(2, "wontfix"))}, nil)
		svc.EXPECT().AddIssueLabels("owner", "repo", int64(42), gomock.Any()).
			Return(lbls(lbl(1, "bug"), lbl(2, "wontfix"), lbl(3, "enhancement")), nil)
		svc.EXPECT().RemoveIssueLabel("owner", "repo", int64(42), int64(2)).Return(nil)
		out.EXPECT().Print(gomock.Any()).Return(nil)

		err := performBatchLabels(nil, []int64{42}, "owner", "repo", "enhancement", "wontfix", svc, out)
		assert.NoError(t, err)
	})

	t.Run("add leaves Updated zero (#37)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(lbls(lbl(1, "bug"), lbl(2, "enhancement")), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: lbls(lbl(1, "bug"))}, nil)
		svc.EXPECT().AddIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, o models.IssueLabelsOption) ([]*models.Label, error) {
				assert.True(t, time.Time(o.Updated).IsZero())
				return lbls(lbl(1, "bug"), lbl(2, "enhancement")), nil
			})
		out.EXPECT().Print(gomock.Any()).Return(nil)

		assert.NoError(t, performBatchLabels(nil, []int64{42}, "owner", "repo", "enhancement", "", svc, out))
	})
}

// TestPerformBatchLabels_Validation guards #69: unknown add-labels hard-fail,
// listing every offender, BEFORE any issue is fetched or mutated.
func TestPerformBatchLabels_Validation(t *testing.T) {
	t.Run("unknown add-label hard-fails before any mutation", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(lbls(lbl(1, "bug")), nil)
		// GetIssue and AddIssueLabels intentionally NOT expected: validation aborts first.
		reported := captureReported(t, out)

		err := performBatchLabels(nil, []int64{42}, "owner", "repo", "ghost", "", svc, out)
		require.Error(t, err)
		require.Error(t, reported())
		assert.Contains(t, reported().Error(), "ghost")
	})

	t.Run("reports ALL unknown add-labels at once", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(lbls(lbl(1, "bug")), nil)
		reported := captureReported(t, out)

		err := performBatchLabels(nil, []int64{42}, "owner", "repo", "ghost,phantom", "", svc, out)
		require.Error(t, err)
		msg := reported().Error()
		assert.True(t, strings.Contains(msg, "ghost") && strings.Contains(msg, "phantom"),
			"expected both unknown labels listed, got: %s", msg)
	})
}

// TestPerformBatchLabels_MultiIndex guards #89: an unknown --remove ref on one
// issue aborts the WHOLE batch with zero mutations on every issue (no partial
// state). Both issues are fetched during the resolve phase, but no label is
// added or removed on either.
func TestPerformBatchLabels_MultiIndex(t *testing.T) {
	t.Run("unknown remove on 2nd issue aborts with zero mutations on all (#89)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		// "ghost" is not a repo label and not on either issue.
		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).
			Return(lbls(lbl(1, "bug")), nil).AnyTimes()
		// Both issues are fetched during the resolve phase...
		svc.EXPECT().GetIssue("owner", "repo", int64(41)).Return(&models.Issue{Labels: lbls(lbl(1, "bug"))}, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: lbls(lbl(1, "bug"))}, nil)
		// ...but AddIssueLabels / RemoveIssueLabel are intentionally NOT expected:
		// gomock fails if either is called (proves no partial state).
		reported := captureReported(t, out)

		err := performBatchLabels(nil, []int64{41, 42}, "owner", "repo", "", "ghost", svc, out)
		require.Error(t, err)
		require.Error(t, reported())
		assert.Contains(t, reported().Error(), "ghost")
	})
}

// --- performAtomicTransition (--from X --to Y) ---

func TestPerformAtomicTransition(t *testing.T) {
	t.Run("resolves --to and transitions from in-review to ready-to-merge", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).
			Return(lbls(lbl(1, "in-review"), lbl(2, "bug"), lbl(3, "ready-to-merge")), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: lbls(lbl(1, "in-review"), lbl(2, "bug"))}, nil)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			Return(lbls(lbl(2, "bug"), lbl(3, "ready-to-merge")), nil)
		out.EXPECT().Print(gomock.Any()).Return(nil)

		assert.NoError(t, performAtomicTransition(nil, []int64{42}, "owner", "repo", "in-review", "ready-to-merge", svc, out))
	})

	t.Run("propagates GetIssue error (--to resolves first)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(lbls(lbl(9, "b")), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(nil, assert.AnError)
		out.EXPECT().PrintError(assert.AnError).Return(nil)

		err := performAtomicTransition(nil, []int64{42}, "owner", "repo", "a", "b", svc, out)
		assert.Error(t, err)
	})

	t.Run("unknown --to hard-fails before any mutation (#69)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(lbls(lbl(1, "bug")), nil)
		// GetIssue and ReplaceIssueLabels intentionally NOT expected.
		reported := captureReported(t, out)

		err := performAtomicTransition(nil, []int64{42}, "owner", "repo", "bug", "ghost", svc, out)
		require.Error(t, err)
		assert.Contains(t, reported().Error(), "ghost")
	})
}

func TestPerformAtomicTransition_WhitespaceTo(t *testing.T) {
	// A whitespace-only --to must error (not panic on toIDs[0]); labelAction
	// trim-checks it, and performAtomicTransition guards len(toIDs)==0 as defense.
	ctrl := gomock.NewController(t)
	svc := mocks.NewMockForgejoService(ctrl)
	out := mocks.NewMockOutputService(ctrl)

	// ResolveLabelIDs early-returns on all-empty input → no ListRepoLabels call;
	// GetIssue/ReplaceIssueLabels must not be called.
	reported := captureReported(t, out)

	err := performAtomicTransition(nil, []int64{42}, "owner", "repo", "bug", "   ", svc, out)
	require.Error(t, err)
	require.Error(t, reported())
}

func TestLabelCmd(t *testing.T) {
	cmd := LabelCmd()
	assert.Equal(t, "label", cmd.Name)
	assert.Equal(t, "Manage labels on an issue", cmd.Usage)
	assert.Equal(t, []string{"labels"}, cmd.Aliases)
	assert.GreaterOrEqual(t, len(cmd.Flags), 5) // repo, add, remove, set, from, to
}

// toInt64s pulls the []any from IssueLabelsOption.Labels back to []int64 for assertions.
func toInt64s(vals []any) []int64 {
	out := make([]int64, 0, len(vals))
	for _, a := range vals {
		if id, ok := a.(int64); ok {
			out = append(out, id)
		}
	}
	return out
}
