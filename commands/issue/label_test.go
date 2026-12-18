package issue

import (
	"strings"
	"testing"
	"time"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/denkhaus/forgejo-cli/internal/testutil"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
	"go.uber.org/mock/gomock"
)

// --- performSetLabels (--set) ---

func TestPerformSetLabels(t *testing.T) {
	t.Run("resolves names to IDs and sets on each issue", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).
			Return(testutil.Lbls(testutil.Lbl(1, "bug"), testutil.Lbl(2, "enhancement")), nil)
		gotIDs := make([][]int64, 0)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, o models.IssueLabelsOption) ([]*models.Label, error) {
				gotIDs = append(gotIDs, testutil.ToInt64s(o.Labels))
				return testutil.Lbls(testutil.Lbl(1, "bug"), testutil.Lbl(2, "enhancement")), nil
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

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(testutil.Lbls(testutil.Lbl(1, "bug")), nil)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(1), gomock.Any()).Return(testutil.Lbls(testutil.Lbl(1, "bug")), nil)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(2), gomock.Any()).Return(testutil.Lbls(testutil.Lbl(1, "bug")), nil)
		out.EXPECT().Print(gomock.Any()).Return(nil)

		err := performSetLabels(nil, []int64{1, 2}, "owner", "repo", []string{"bug"}, svc, out)
		assert.NoError(t, err)
	})

	t.Run("propagates ReplaceIssueLabels error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(testutil.Lbls(testutil.Lbl(1, "bug")), nil)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).Return(nil, assert.AnError)
		out.EXPECT().PrintError(assert.AnError).Return(nil)

		err := performSetLabels(nil, []int64{42}, "owner", "repo", []string{"bug"}, svc, out)
		assert.Error(t, err)
	})

	t.Run("leaves Updated zero (server stamps it; #37)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(testutil.Lbls(testutil.Lbl(1, "bug")), nil)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, o models.IssueLabelsOption) ([]*models.Label, error) {
				assert.True(t, time.Time(o.Updated).IsZero())
				return testutil.Lbls(testutil.Lbl(1, "bug")), nil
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

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(testutil.Lbls(testutil.Lbl(1, "bug")), nil)
		// ReplaceIssueLabels is intentionally NOT expected: validation must abort first.
		reported := testutil.CaptureReported(t, out)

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
			Return(testutil.Lbls(testutil.Lbl(1, "bug"), testutil.Lbl(2, "enhancement")), nil)
		reported := testutil.CaptureReported(t, out)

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
		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(testutil.Lbls(), nil)
		gotIDs := make([][]int64, 0)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, o models.IssueLabelsOption) ([]*models.Label, error) {
				gotIDs = append(gotIDs, testutil.ToInt64s(o.Labels))
				return testutil.Lbls(testutil.Lbl(7, "x")), nil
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
			Return(testutil.Lbls(testutil.Lbl(1, "bug"), testutil.Lbl(2, "enhancement")), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: testutil.Lbls(testutil.Lbl(1, "bug"))}, nil)
		gotIDs := make([][]int64, 0)
		svc.EXPECT().AddIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, o models.IssueLabelsOption) ([]*models.Label, error) {
				gotIDs = append(gotIDs, testutil.ToInt64s(o.Labels))
				return testutil.Lbls(testutil.Lbl(1, "bug"), testutil.Lbl(2, "enhancement")), nil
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
			Return(&models.Issue{Labels: testutil.Lbls(testutil.Lbl(1, "bug"), testutil.Lbl(2, "wontfix"))}, nil)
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
			Return(testutil.Lbls(testutil.Lbl(1, "bug"), testutil.Lbl(2, "wontfix"), testutil.Lbl(3, "enhancement")), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: testutil.Lbls(testutil.Lbl(1, "bug"), testutil.Lbl(2, "wontfix"))}, nil)
		svc.EXPECT().AddIssueLabels("owner", "repo", int64(42), gomock.Any()).
			Return(testutil.Lbls(testutil.Lbl(1, "bug"), testutil.Lbl(2, "wontfix"), testutil.Lbl(3, "enhancement")), nil)
		svc.EXPECT().RemoveIssueLabel("owner", "repo", int64(42), int64(2)).Return(nil)
		out.EXPECT().Print(gomock.Any()).Return(nil)

		err := performBatchLabels(nil, []int64{42}, "owner", "repo", "enhancement", "wontfix", svc, out)
		assert.NoError(t, err)
	})

	t.Run("add leaves Updated zero (#37)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(testutil.Lbls(testutil.Lbl(1, "bug"), testutil.Lbl(2, "enhancement")), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: testutil.Lbls(testutil.Lbl(1, "bug"))}, nil)
		svc.EXPECT().AddIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, o models.IssueLabelsOption) ([]*models.Label, error) {
				assert.True(t, time.Time(o.Updated).IsZero())
				return testutil.Lbls(testutil.Lbl(1, "bug"), testutil.Lbl(2, "enhancement")), nil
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

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(testutil.Lbls(testutil.Lbl(1, "bug")), nil)
		// GetIssue and AddIssueLabels intentionally NOT expected: validation aborts first.
		reported := testutil.CaptureReported(t, out)

		err := performBatchLabels(nil, []int64{42}, "owner", "repo", "ghost", "", svc, out)
		require.Error(t, err)
		require.Error(t, reported())
		assert.Contains(t, reported().Error(), "ghost")
	})

	t.Run("reports ALL unknown add-labels at once", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(testutil.Lbls(testutil.Lbl(1, "bug")), nil)
		reported := testutil.CaptureReported(t, out)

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
			Return(testutil.Lbls(testutil.Lbl(1, "bug")), nil).AnyTimes()
		// Both issues are fetched during the resolve phase...
		svc.EXPECT().GetIssue("owner", "repo", int64(41)).Return(&models.Issue{Labels: testutil.Lbls(testutil.Lbl(1, "bug"))}, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: testutil.Lbls(testutil.Lbl(1, "bug"))}, nil)
		// ...but AddIssueLabels / RemoveIssueLabel are intentionally NOT expected:
		// gomock fails if either is called (proves no partial state).
		reported := testutil.CaptureReported(t, out)

		err := performBatchLabels(nil, []int64{41, 42}, "owner", "repo", "", "ghost", svc, out)
		require.Error(t, err)
		require.Error(t, reported())
		assert.Contains(t, reported().Error(), "ghost")
	})
}

// --- performLabelTransition (--from X --to Y, with optional --add/--remove) ---

func TestPerformLabelTransition(t *testing.T) {
	t.Run("prints the shared transition result", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).
			Return(testutil.Lbls(testutil.Lbl(1, "in-review"), testutil.Lbl(2, "bug"), testutil.Lbl(3, "ready-to-merge")), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: testutil.Lbls(testutil.Lbl(1, "in-review"), testutil.Lbl(2, "bug"))}, nil)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			Return(testutil.Lbls(testutil.Lbl(2, "bug"), testutil.Lbl(3, "ready-to-merge")), nil)
		out.EXPECT().Print(gomock.Any()).DoAndReturn(func(v any) error {
			results, ok := v.([]shared.LabelOperationResponse)
			require.True(t, ok, "Print must receive the transition results, got %T", v)
			require.Len(t, results, 1)
			assert.Equal(t, shared.LabelOperationResponse{
				Status:  output.FieldSuccess,
				Action:  "transition",
				Num:     42,
				Labels:  []string{"bug", "ready-to-merge"},
				From:    "in-review",
				To:      "ready-to-merge",
				Message: "Transitioned label from 'in-review' to 'ready-to-merge'",
			}, results[0])
			return nil
		})

		action := &shared.LabelAction{Kind: shared.LabelActionTransition, From: "in-review", To: "ready-to-merge"}
		assert.NoError(t, performLabelTransition([]int64{42}, "owner", "repo", action, svc, out))
	})

	t.Run("reports a missing --from and exits 1 without a mutation (#160)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).AnyTimes().
			Return(testutil.Lbls(testutil.Lbl(1, "in-review"), testutil.Lbl(3, "ready-to-merge")), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: testutil.Lbls(testutil.Lbl(2, "bug"))}, nil)
		// ReplaceIssueLabels is intentionally NOT expected.
		reported := testutil.CaptureReported(t, out)

		action := &shared.LabelAction{Kind: shared.LabelActionTransition, From: "in-review", To: "ready-to-merge"}
		err := performLabelTransition([]int64{42}, "owner", "repo", action, svc, out)
		require.Error(t, err)
		assert.Contains(t, reported().Error(), "is not on issue 42")
	})
}

// --- labelAction (flag validation + dispatch) ---

// runLabelAction runs the real command end-to-end against mock services.
func runLabelAction(svc *mocks.MockForgejoService, out *mocks.MockOutputService, args ...string) error {
	return testutil.RunAsSubcommand(testutil.InjectorContext(svc, out), LabelCmd(), append([]string{"42", "--repo", "owner/repo"}, args...)...)
}

// TestLabelAction_Validation drives the real command: every invalid flag
// combination exits 1 with its message before any service call.
func TestLabelAction_Validation(t *testing.T) {
	for _, tc := range testutil.InvalidLabelActions() {
		t.Run(tc.Name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			// No expectations: any service call fails the test.
			svc := mocks.NewMockForgejoService(ctrl)
			out := mocks.NewMockOutputService(ctrl)

			err := runLabelAction(svc, out, tc.Args...)
			require.ErrorContains(t, err, tc.WantErr)
			var exitErr cli.ExitCoder
			require.ErrorAs(t, err, &exitErr)
			assert.Equal(t, 1, exitErr.ExitCode())
		})
	}
}

// TestLabelAction_Dispatch maps each validated operation to the service calls
// it must produce.
func TestLabelAction_Dispatch(t *testing.T) {
	inReview := testutil.Lbl(1, "in-review")
	wontfix := testutil.Lbl(2, "wontfix")
	readyToMerge := testutil.Lbl(3, "ready-to-merge")
	bug := testutil.Lbl(4, "bug")

	t.Run("transition with extra --add/--remove", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).
			Return(testutil.Lbls(inReview, wontfix, readyToMerge, bug), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: testutil.Lbls(inReview, wontfix)}, nil)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).
			DoAndReturn(func(_, _ string, _ int64, o models.IssueLabelsOption) ([]*models.Label, error) {
				assert.Equal(t, []int64{3, 4}, testutil.ToInt64s(o.Labels))
				return testutil.Lbls(readyToMerge, bug), nil
			})
		out.EXPECT().Print(gomock.Any()).Return(nil)

		require.NoError(t, runLabelAction(svc, out, "--from", "in-review", "--to", "ready-to-merge", "--add", "bug", "--remove", "wontfix"))
	})

	t.Run("set", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(testutil.Lbls(bug), nil)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).Return(testutil.Lbls(bug), nil)
		out.EXPECT().Print(gomock.Any()).Return(nil)

		require.NoError(t, runLabelAction(svc, out, "--set", "bug"))
	})

	t.Run("add and remove", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(testutil.Lbls(wontfix, bug), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: testutil.Lbls(wontfix)}, nil)
		svc.EXPECT().AddIssueLabels("owner", "repo", int64(42), gomock.Any()).Return(testutil.Lbls(wontfix, bug), nil)
		svc.EXPECT().RemoveIssueLabel("owner", "repo", int64(42), int64(2)).Return(nil)
		out.EXPECT().Print(gomock.Any()).Return(nil)

		require.NoError(t, runLabelAction(svc, out, "--add", "bug", "--remove", "wontfix"))
	})
}

func TestLabelCmd(t *testing.T) {
	cmd := LabelCmd()
	assert.Equal(t, "label", cmd.Name)
	assert.Equal(t, "Manage labels on an issue", cmd.Usage)
	assert.Equal(t, []string{"labels"}, cmd.Aliases)
	assert.GreaterOrEqual(t, len(cmd.Flags), 5) // repo, add, remove, set, from, to
}
