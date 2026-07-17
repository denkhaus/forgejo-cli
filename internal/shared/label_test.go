package shared_test

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/shared"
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
			Times(2).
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
