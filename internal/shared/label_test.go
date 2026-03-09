package shared_test

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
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

func TestStringsToAny(t *testing.T) {
	t.Run("converts string slice to any slice", func(t *testing.T) {
		strings := []string{"bug", "enhancement"}

		result := shared.StringsToAny(strings)

		if len(result) != 2 {
			t.Fatalf("expected 2 items, got: %d", len(result))
		}
		if result[0] != "bug" || result[1] != "enhancement" {
			t.Errorf("unexpected result: %v", result)
		}
	})

	t.Run("handles empty slice", func(t *testing.T) {
		result := shared.StringsToAny([]string{})
		if len(result) != 0 {
			t.Errorf("expected empty slice, got: %d items", len(result))
		}
	})

	t.Run("handles nil slice", func(t *testing.T) {
		result := shared.StringsToAny(nil)
		if len(result) != 0 {
			t.Errorf("expected empty slice, got: %d items", len(result))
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

	t.Run("StringsToAny preserves string types", func(t *testing.T) {
		strings := []string{"a", "b", "c"}

		result := shared.StringsToAny(strings)

		for i, item := range result {
			if s, ok := item.(string); ok {
				if s != strings[i] {
					t.Errorf("expected %s at index %d, got: %s", strings[i], i, s)
				}
			} else {
				t.Errorf("expected string at index %d, got: %T", i, item)
			}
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
