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

// TestFilterNames covers the shared --remove name filter.
func TestFilterNames(t *testing.T) {
	labels := []string{"bug", "enhancement", "ready-to-merge"}
	assert.Equal(t, []string{"enhancement", "ready-to-merge"}, shared.FilterNames(labels, "bug"))
	assert.Equal(t, []string{"bug", "ready-to-merge"}, shared.FilterNames(labels, "ENHANCEMENT")) // case-insensitive
	assert.Equal(t, []string{"bug", "enhancement", "ready-to-merge"}, shared.FilterNames(labels, "nonexistent"))
	assert.Empty(t, shared.FilterNames(nil, "bug"))
}
