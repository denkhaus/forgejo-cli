package shared_test

import (
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/denkhaus/forgejo-cli/internal/testutil"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// runTransition calls shared.PerformLabelTransition against the mock service
// with the issue flavor of fetchLabels.
func runTransition(indexes []int64, from, to string, add, remove []string, svc *mocks.MockForgejoService) ([]shared.LabelOperationResponse, error) {
	return shared.PerformLabelTransition(
		indexes, "owner", "repo", from, to, add, remove,
		testutil.FetchIssueLabels(svc), svc, "success", "issue",
	)
}

// expectReplace asserts the replacement payload sent for one issue and lets
// the caller shape the labels the server reports back.
func expectReplace(t *testing.T, svc *mocks.MockForgejoService, index int64, want []int64, result []*models.Label) {
	t.Helper()
	svc.EXPECT().ReplaceIssueLabels("owner", "repo", index, gomock.Any()).
		DoAndReturn(func(_, _ string, _ int64, o models.IssueLabelsOption) ([]*models.Label, error) {
			assert.Equal(t, want, testutil.ToInt64s(o.Labels))
			return result, nil
		})
}

// TestPerformLabelTransition covers the two-phase transition (#160): every
// label is resolved and --from is confirmed on every resource BEFORE anything
// is mutated; each resource then gets one replacement request.
func TestPerformLabelTransition(t *testing.T) {
	agentReady := testutil.Lbl(1, "agent-ready")
	bug := testutil.Lbl(2, "bug")
	agentClaimed := testutil.Lbl(3, "agent/claimed")
	repoLabels := testutil.Lbls(agentReady, bug, agentClaimed)
	after := testutil.Lbls(bug, agentClaimed)

	t.Run("replaces --from with --to in one request per issue", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(1).Return(repoLabels, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: testutil.Lbls(agentReady, bug)}, nil)
		expectReplace(t, svc, 42, []int64{2, 3}, after)

		results, err := runTransition([]int64{42}, "agent-ready", "agent/claimed", nil, nil, svc)
		require.NoError(t, err)
		require.Len(t, results, 1)
		assert.Equal(t, shared.LabelOperationResponse{
			Status:  "success",
			Action:  "transition",
			Num:     42,
			Labels:  []string{"bug", "agent/claimed"},
			From:    "agent-ready",
			To:      "agent/claimed",
			Message: "Transitioned label from 'agent-ready' to 'agent/claimed'",
		}, results[0])
	})

	t.Run("carries extra --add and --remove in the same request", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		// --to and --add resolve in a single repo lookup.
		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(1).
			Return(testutil.Lbls(agentReady, bug, agentClaimed, testutil.Lbl(4, "wontfix"), testutil.Lbl(5, "enhancement")), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: testutil.Lbls(agentReady, bug, testutil.Lbl(4, "wontfix"))}, nil)
		expectReplace(t, svc, 42, []int64{2, 3, 5}, after)

		results, err := runTransition([]int64{42}, "agent-ready", "agent/claimed", []string{"enhancement"}, []string{"wontfix"}, svc)
		require.NoError(t, err)
		require.Len(t, results, 1)
		assert.Equal(t, "Transitioned label from 'agent-ready' to 'agent/claimed'; added 'enhancement'; removed 'wontfix'", results[0].Message)
	})

	t.Run("collapses redundant --add and --remove refs onto single IDs", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		// --add names --to (by name) and --remove names --from (by ID and by
		// name): the replacement carries each label once.
		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(1).Return(repoLabels, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: testutil.Lbls(agentReady, bug)}, nil)
		expectReplace(t, svc, 42, []int64{2, 3}, after)

		results, err := runTransition([]int64{42}, "agent-ready", "agent/claimed", []string{"AGENT/CLAIMED"}, []string{"1", "agent-ready"}, svc)
		require.NoError(t, err)
		require.Len(t, results, 1)
		assert.Equal(t, "Transitioned label from 'agent-ready' to 'agent/claimed'; added 'AGENT/CLAIMED'; removed '1', 'agent-ready'", results[0].Message)
	})

	t.Run("a label in both --add and --remove ends up removed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		// "wontfix" sits on the issue, so both refs resolve from the current
		// labels and --to/--add need the only repo lookup.
		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(1).
			Return(testutil.Lbls(agentReady, bug, agentClaimed, testutil.Lbl(4, "wontfix"), testutil.Lbl(5, "enhancement")), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).
			Return(&models.Issue{Labels: testutil.Lbls(agentReady, bug, testutil.Lbl(4, "wontfix"))}, nil)
		expectReplace(t, svc, 42, []int64{2, 3, 5}, testutil.Lbls(bug, agentClaimed, testutil.Lbl(5, "enhancement")))

		_, err := runTransition([]int64{42}, "agent-ready", "agent/claimed", []string{"wontfix", "enhancement"}, []string{"wontfix"}, svc)
		require.NoError(t, err)
	})

	t.Run("applies to every issue that carries --from", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(1).Return(repoLabels, nil)
		both := testutil.Lbls(agentReady, bug)
		svc.EXPECT().GetIssue("owner", "repo", int64(41)).Return(&models.Issue{Labels: both}, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: both}, nil)
		expectReplace(t, svc, 41, []int64{2, 3}, after)
		expectReplace(t, svc, 42, []int64{2, 3}, after)

		results, err := runTransition([]int64{41, 42}, "agent-ready", "agent/claimed", nil, nil, svc)
		require.NoError(t, err)
		require.Len(t, results, 2)
		assert.Equal(t, int64(41), results[0].Num)
		assert.Equal(t, int64(42), results[1].Num)
	})

	t.Run("resolves --from from the current labels, incl. org-scoped ones", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		// "org/state" is on the issue but not in the repo's label list, so it
		// resolves from the current labels: one lookup, for --to only.
		orgState := testutil.Lbl(100, "org/state")
		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(1).Return(testutil.Lbls(bug, agentClaimed), nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: testutil.Lbls(orgState, bug)}, nil)
		expectReplace(t, svc, 42, []int64{2, 3}, after)

		results, err := runTransition([]int64{42}, "org/state", "agent/claimed", nil, nil, svc)
		require.NoError(t, err)
		assert.Equal(t, "org/state", results[0].From)
	})

	t.Run("resolves a numeric --from by ID on the current labels", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(1).Return(repoLabels, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: testutil.Lbls(agentReady, bug)}, nil)
		expectReplace(t, svc, 42, []int64{2, 3}, after)

		_, err := runTransition([]int64{42}, "1", "agent/claimed", nil, nil, svc)
		require.NoError(t, err)
	})

	t.Run("--from not on the issue hard-fails before any mutation (#160)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		// Two lookups: --to, then --from falling back to the repo (it exists
		// there but is not on the issue). No ReplaceIssueLabels is expected.
		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(2).Return(repoLabels, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: testutil.Lbls(agentClaimed)}, nil)

		_, err := runTransition([]int64{42}, "agent-ready", "agent/claimed", nil, nil, svc)
		require.ErrorContains(t, err, `label "agent-ready" is not on issue 42`)
	})

	t.Run("a numeric --from missing from the issue hard-fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		// A numeric ref passes through unchecked, so only --to hits the repo.
		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(1).Return(repoLabels, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: testutil.Lbls(bug)}, nil)

		_, err := runTransition([]int64{42}, "9", "agent/claimed", nil, nil, svc)
		require.ErrorContains(t, err, `label "9" is not on issue 42`)
	})

	t.Run("one issue without --from aborts the whole batch with zero mutations (#160)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(2).Return(repoLabels, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(41)).Return(&models.Issue{Labels: testutil.Lbls(agentReady, bug)}, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: testutil.Lbls(bug)}, nil)

		_, err := runTransition([]int64{41, 42}, "agent-ready", "agent/claimed", nil, nil, svc)
		require.ErrorContains(t, err, `label "agent-ready" is not on issue 42`)
	})

	t.Run("names every issue without --from", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(3).Return(repoLabels, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(41)).Return(&models.Issue{Labels: testutil.Lbls(bug)}, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: testutil.Lbls()}, nil)

		_, err := runTransition([]int64{41, 42}, "agent-ready", "agent/claimed", nil, nil, svc)
		require.ErrorContains(t, err, `label "agent-ready" is not on issue 41, issue 42`)
	})

	t.Run("unknown --from is reported as not found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(2).Return(repoLabels, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: testutil.Lbls(agentReady, bug)}, nil)

		_, err := runTransition([]int64{42}, "ghost", "agent/claimed", nil, nil, svc)
		require.ErrorContains(t, err, "label(s) not found: ghost")
	})

	t.Run("unknown --remove ref aborts before any mutation", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(2).Return(repoLabels, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: testutil.Lbls(agentReady, bug)}, nil)

		_, err := runTransition([]int64{42}, "agent-ready", "agent/claimed", nil, []string{"ghost"}, svc)
		require.ErrorContains(t, err, "label(s) not found: ghost")
	})

	t.Run("unknown --to or --add hard-fails before any fetch", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Times(2).Return(repoLabels, nil)

		_, err := runTransition([]int64{42}, "agent-ready", "ghost", nil, nil, svc)
		require.ErrorContains(t, err, "label(s) not found: ghost")

		_, err = runTransition([]int64{42}, "agent-ready", "agent/claimed", []string{"phantom"}, nil, svc)
		require.ErrorContains(t, err, "label(s) not found: phantom")
	})

	t.Run("propagates a fetch error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(repoLabels, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(nil, assert.AnError)

		_, err := runTransition([]int64{42}, "agent-ready", "agent/claimed", nil, nil, svc)
		require.ErrorIs(t, err, assert.AnError)
	})

	t.Run("propagates a ReplaceIssueLabels error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(repoLabels, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: testutil.Lbls(agentReady, bug)}, nil)
		svc.EXPECT().ReplaceIssueLabels("owner", "repo", int64(42), gomock.Any()).Return(nil, assert.AnError)

		_, err := runTransition([]int64{42}, "agent-ready", "agent/claimed", nil, nil, svc)
		require.ErrorIs(t, err, assert.AnError)
	})

	t.Run("whitespace-only --to errors without any call", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		// No expectations: any service call fails the test.
		_, err := runTransition([]int64{42}, "agent-ready", "   ", nil, nil, svc)
		require.ErrorContains(t, err, "--to label is required")
	})
}
