package shared_test

import (
	"strings"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// Test pure utility functions that don't require mocks
// ResolveLabelName is tested indirectly via commands/issue/label_test.go

func TestLabels2LabelNames(t *testing.T) {
	t.Run("converts label slice to name slice", func(t *testing.T) {
		labels := []*models.Label{
			{ID: 1, Name: "bug"},
			{ID: 2, Name: "enhancement"},
			{ID: 3, Name: "ready-to-merge"},
		}

		names := shared.Labels2LabelNames(labels)

		if len(names) != 3 {
			t.Fatalf("expected 3 names, got: %d", len(names))
		}
		if names[0] != "bug" || names[1] != "enhancement" || names[2] != "ready-to-merge" {
			t.Errorf("unexpected names: %v", names)
		}
	})

	t.Run("handles empty slice", func(t *testing.T) {
		names := shared.Labels2LabelNames([]*models.Label{})
		// Empty slice returns empty slice (not nil) due to make with capacity
		if len(names) != 0 {
			t.Errorf("expected empty slice, got: %v", names)
		}
	})

	t.Run("handles nil slice", func(t *testing.T) {
		names := shared.Labels2LabelNames(nil)
		// Should return empty slice (not nil) for jq compatibility
		if names == nil {
			t.Errorf("expected empty slice, got nil")
		}
		if len(names) != 0 {
			t.Errorf("expected empty slice, got: %v", names)
		}
	})
}

// Edge case tests
func TestLabelUtilitiesEdgeCases(t *testing.T) {
	t.Run("Labels2LabelNames preserves order", func(t *testing.T) {
		labels := []*models.Label{
			{ID: 3, Name: "zebra"},
			{ID: 1, Name: "alpha"},
			{ID: 2, Name: "beta"},
		}

		names := shared.Labels2LabelNames(labels)

		// Order should be preserved, not sorted
		if len(names) != 3 || names[0] != "zebra" || names[1] != "alpha" || names[2] != "beta" {
			t.Errorf("unexpected order: %v", names)
		}
	})

	t.Run("Labels2LabelNames with special characters", func(t *testing.T) {
		labels := []*models.Label{
			{ID: 1, Name: "ready-to-merge"},
			{ID: 2, Name: "in-review"},
			{ID: 3, Name: "needs-review"},
		}

		names := shared.Labels2LabelNames(labels)

		if len(names) != 3 {
			t.Fatalf("expected 3 names, got: %d", len(names))
		}
		if names[0] != "ready-to-merge" || names[1] != "in-review" || names[2] != "needs-review" {
			t.Errorf("unexpected names: %v", names)
		}
	})
}

// Note: ResolveLabelName is tested indirectly via commands/issue/label_test.go
// which has access to the central mocks package without import cycle issues

// TestResolveLabelIDs covers the canonical list resolver shared by every
// label-applying path. Numeric entries pass through; names resolve to IDs via
// the repo's label list; whitespace/empty entries are ignored.
func TestResolveLabelIDs(t *testing.T) {
	t.Run("mixes numeric IDs and names, trims whitespace", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Times(1).
			Return([]*models.Label{
				{ID: 9, Name: "bug"},
				{ID: 7, Name: "enhancement"},
			}, nil)

		ids, err := shared.ResolveLabelIDs("owner", "repo", []string{"5", "bug", " enhancement ", ""}, svc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(ids) != 3 || ids[0] != 5 || ids[1] != 9 || ids[2] != 7 {
			t.Errorf("expected [5 9 7], got: %v", ids)
		}
	})

	t.Run("unknown name errors loudly", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return([]*models.Label{{ID: 9, Name: "bug"}}, nil)

		if _, err := shared.ResolveLabelIDs("owner", "repo", []string{"ghost"}, svc); err == nil {
			t.Fatal("expected error for unknown label name, got nil")
		}
	})

	t.Run("reports ALL unknown names, not just the first (#69)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().
			ListRepoLabels("owner", "repo", gomock.Any()).
			Return([]*models.Label{{ID: 9, Name: "bug"}}, nil)

		_, err := shared.ResolveLabelIDs("owner", "repo", []string{"bug", "ghost", "phantom"}, svc)
		if err == nil {
			t.Fatal("expected error listing unknown labels, got nil")
		}
		// "bug" resolves; both "ghost" and "phantom" must appear in one message.
		if !strings.Contains(err.Error(), "ghost") || !strings.Contains(err.Error(), "phantom") {
			t.Errorf("expected error to list both unknown labels (ghost, phantom), got: %v", err)
		}
	})

	t.Run("empty input returns empty slice", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		ids, err := shared.ResolveLabelIDs("owner", "repo", nil, svc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(ids) != 0 {
			t.Errorf("expected empty slice, got: %v", ids)
		}
	})
}

// TestResolveLabelRefFromLabelsOrRepo covers the shared --remove resolver: a
// numeric ref passes through; a name is matched against the resource's current
// labels first (incl. org labels), then the repo's labels.
func TestResolveLabelRefFromLabelsOrRepo(t *testing.T) {
	t.Run("numeric ID passes through", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		id, err := shared.ResolveLabelRefFromLabelsOrRepo("owner", "repo", "123", nil, svc)
		assert.NoError(t, err)
		assert.Equal(t, int64(123), id)
	})
	t.Run("resolves from current labels (org label case), no API call", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		current := []*models.Label{{ID: 100, Name: "ready-to-review"}}
		id, err := shared.ResolveLabelRefFromLabelsOrRepo("owner", "repo", "ready-to-review", current, svc)
		assert.NoError(t, err)
		assert.Equal(t, int64(100), id)
	})
	t.Run("resolves from current labels case insensitive", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		current := []*models.Label{{ID: 100, Name: "Ready-To-Review"}}
		id, err := shared.ResolveLabelRefFromLabelsOrRepo("owner", "repo", "ready-to-review", current, svc)
		assert.NoError(t, err)
		assert.Equal(t, int64(100), id)
	})
	t.Run("falls back to repo labels when not in current", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return([]*models.Label{{ID: 200, Name: "enhancement"}}, nil)
		id, err := shared.ResolveLabelRefFromLabelsOrRepo("owner", "repo", "enhancement", []*models.Label{{ID: 100, Name: "bug"}}, svc)
		assert.NoError(t, err)
		assert.Equal(t, int64(200), id)
	})
	t.Run("errors when not found anywhere", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return([]*models.Label{{ID: 200, Name: "enhancement"}}, nil)
		_, err := shared.ResolveLabelRefFromLabelsOrRepo("owner", "repo", "nonexistent", []*models.Label{{ID: 100, Name: "bug"}}, svc)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})
}

// TestPerformBatchLabels covers the two-phase all-or-nothing batch (#89): adds
// and removes are resolved against every resource's current labels BEFORE any
// mutation, so an unknown remove ref aborts the whole batch with zero changes.
func TestPerformBatchLabels(t *testing.T) {
	// fetchIssues wraps svc.GetIssue so the helper's fetchLabels closure maps to
	// an expected GetIssue call per index.
	fetchIssues := func(svc *mocks.MockForgejoService) func(int64) ([]*models.Label, error) {
		return func(index int64) ([]*models.Label, error) {
			iss, err := svc.GetIssue("owner", "repo", index)
			if err != nil {
				return nil, err
			}
			return iss.Labels, nil
		}
	}

	t.Run("multi-index add+remove happy path", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		repoLabels := []*models.Label{{ID: 1, Name: "bug"}, {ID: 2, Name: "wontfix"}, {ID: 3, Name: "enhancement"}}
		issueLabels := []*models.Label{{ID: 1, Name: "bug"}, {ID: 2, Name: "wontfix"}}

		// Phase 0: resolve add label "enhancement".
		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).Return(repoLabels, nil)
		// Phase 1: fetch each issue (remove ref "wontfix" resolves from current labels).
		svc.EXPECT().GetIssue("owner", "repo", int64(41)).Return(&models.Issue{Labels: issueLabels}, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: issueLabels}, nil)
		// Phase 2: add then remove, per issue.
		afterAdd := []*models.Label{{ID: 1, Name: "bug"}, {ID: 2, Name: "wontfix"}, {ID: 3, Name: "enhancement"}}
		svc.EXPECT().AddIssueLabels("owner", "repo", int64(41), gomock.Any()).Return(afterAdd, nil)
		svc.EXPECT().AddIssueLabels("owner", "repo", int64(42), gomock.Any()).Return(afterAdd, nil)
		svc.EXPECT().RemoveIssueLabel("owner", "repo", int64(41), int64(2)).Return(nil)
		svc.EXPECT().RemoveIssueLabel("owner", "repo", int64(42), int64(2)).Return(nil)

		results, err := shared.PerformBatchLabels(
			[]int64{41, 42}, "owner", "repo",
			[]string{"enhancement"}, []string{"wontfix"},
			fetchIssues(svc), svc, "success", "issue",
		)
		if !assert.NoError(t, err) {
			return
		}
		assert.Len(t, results, 2)
		for _, r := range results {
			assert.Equal(t, "batch", r.Action)
			assert.Equal(t, "success", r.Status)
			assert.Equal(t, []string{"bug", "enhancement"}, r.Labels)
		}
	})

	t.Run("unknown remove ref aborts with zero mutations on ALL (#89)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		// "ghost" is on neither issue and is not a repo label.
		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).
			Return([]*models.Label{{ID: 1, Name: "bug"}}, nil).AnyTimes()
		// Phase 1 fetches BOTH issues before aborting.
		svc.EXPECT().GetIssue("owner", "repo", int64(41)).Return(&models.Issue{Labels: []*models.Label{{ID: 1, Name: "bug"}}}, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: []*models.Label{{ID: 1, Name: "bug"}}}, nil)
		// No AddIssueLabels / RemoveIssueLabel EXPECTs: gomock fails the test if
		// either is called (proves no partial state was applied).

		_, err := shared.PerformBatchLabels(
			[]int64{41, 42}, "owner", "repo",
			nil, []string{"ghost"},
			fetchIssues(svc), svc, "success", "issue",
		)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "ghost")
	})

	t.Run("all unknown remove refs reported together, deduped across issues", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).
			Return([]*models.Label{{ID: 1, Name: "bug"}}, nil).AnyTimes()
		svc.EXPECT().GetIssue("owner", "repo", int64(41)).Return(&models.Issue{Labels: []*models.Label{{ID: 1, Name: "bug"}}}, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: []*models.Label{{ID: 1, Name: "bug"}}}, nil)

		_, err := shared.PerformBatchLabels(
			[]int64{41, 42}, "owner", "repo",
			nil, []string{"ghost", "phantom"},
			fetchIssues(svc), svc, "success", "issue",
		)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "ghost")
		assert.Contains(t, err.Error(), "phantom")
		// Each unknown appears once despite failing on two issues.
		assert.Equal(t, 1, strings.Count(err.Error(), "ghost"))
		assert.Equal(t, 1, strings.Count(err.Error(), "phantom"))
	})

	t.Run("add-only across multiple issues", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		svc.EXPECT().ListRepoLabels("owner", "repo", gomock.Any()).
			Return([]*models.Label{{ID: 3, Name: "enhancement"}}, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(41)).Return(&models.Issue{Labels: []*models.Label{{ID: 1, Name: "bug"}}}, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: []*models.Label{{ID: 1, Name: "bug"}}}, nil)
		afterAdd := []*models.Label{{ID: 1, Name: "bug"}, {ID: 3, Name: "enhancement"}}
		svc.EXPECT().AddIssueLabels("owner", "repo", int64(41), gomock.Any()).Return(afterAdd, nil)
		svc.EXPECT().AddIssueLabels("owner", "repo", int64(42), gomock.Any()).Return(afterAdd, nil)

		results, err := shared.PerformBatchLabels(
			[]int64{41, 42}, "owner", "repo",
			[]string{"enhancement"}, nil,
			fetchIssues(svc), svc, "success", "issue",
		)
		if !assert.NoError(t, err) {
			return
		}
		assert.Len(t, results, 2)
		for _, r := range results {
			assert.Equal(t, "add", r.Action)
			assert.Equal(t, []string{"bug", "enhancement"}, r.Labels)
		}
	})

	t.Run("remove-only across multiple issues (hasAdd==false apply branch)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		// No adds. "wontfix" is present on both issues, so it resolves from
		// current labels with no ListRepoLabels call.
		both := []*models.Label{{ID: 1, Name: "bug"}, {ID: 2, Name: "wontfix"}}
		svc.EXPECT().GetIssue("owner", "repo", int64(41)).Return(&models.Issue{Labels: both}, nil)
		svc.EXPECT().GetIssue("owner", "repo", int64(42)).Return(&models.Issue{Labels: both}, nil)
		svc.EXPECT().RemoveIssueLabel("owner", "repo", int64(41), int64(2)).Return(nil)
		svc.EXPECT().RemoveIssueLabel("owner", "repo", int64(42), int64(2)).Return(nil)

		results, err := shared.PerformBatchLabels(
			[]int64{41, 42}, "owner", "repo",
			nil, []string{"wontfix"},
			fetchIssues(svc), svc, "success", "issue",
		)
		if !assert.NoError(t, err) {
			return
		}
		assert.Len(t, results, 2)
		for _, r := range results {
			assert.Equal(t, "remove", r.Action)
			assert.Equal(t, []string{"bug"}, r.Labels)
		}
	})

	t.Run("numeric remove ref drops the label from the response (#91)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		// "wontfix" is on the issue as ID 2 and is removed by the numeric ref "2".
		// A name-based filter on the ref "2" would be a no-op and leave "wontfix"
		// in the response; filtering by the resolved ID drops it correctly.
		both := []*models.Label{{ID: 1, Name: "bug"}, {ID: 2, Name: "wontfix"}}
		// Numeric refs resolve with no ListRepoLabels call (addLabels is empty, so
		// Phase 0 doesn't look up repo labels either).
		svc.EXPECT().GetIssue("owner", "repo", int64(41)).Return(&models.Issue{Labels: both}, nil)
		svc.EXPECT().RemoveIssueLabel("owner", "repo", int64(41), int64(2)).Return(nil)

		results, err := shared.PerformBatchLabels(
			[]int64{41}, "owner", "repo",
			nil, []string{"2"},
			fetchIssues(svc), svc, "success", "issue",
		)
		if !assert.NoError(t, err) {
			return
		}
		assert.Len(t, results, 1)
		assert.Equal(t, "remove", results[0].Action)
		assert.Equal(t, []string{"bug"}, results[0].Labels)
	})

	t.Run("duplicate remove refs collapse to one RemoveIssueLabel (#91)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)

		// "wontfix" is ID 2; "--remove wontfix,2" resolves both refs to ID 2 and
		// must call RemoveIssueLabel once, not twice — a non-idempotent DELETE
		// would otherwise error mid-apply and break the batch's atomicity.
		both := []*models.Label{{ID: 1, Name: "bug"}, {ID: 2, Name: "wontfix"}}
		svc.EXPECT().GetIssue("owner", "repo", int64(41)).Return(&models.Issue{Labels: both}, nil)
		svc.EXPECT().RemoveIssueLabel("owner", "repo", int64(41), int64(2)).Return(nil).Times(1)

		results, err := shared.PerformBatchLabels(
			[]int64{41}, "owner", "repo",
			nil, []string{"wontfix", "2"},
			fetchIssues(svc), svc, "success", "issue",
		)
		if !assert.NoError(t, err) {
			return
		}
		assert.Len(t, results, 1)
		assert.Equal(t, []string{"bug"}, results[0].Labels)
	})
}
