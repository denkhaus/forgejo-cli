package pr

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
)

func TestFilterPRsByLabels(t *testing.T) {
	tests := []struct {
		name         string
		prs          []*models.PullRequest
		hasLabel     string
		missingLabel string
		expectedLen  int
	}{
		{
			name: "filter by has-label only",
			prs: []*models.PullRequest{
				{Index: 1, Labels: []*models.Label{{Name: "ready-to-review"}}},
				{Index: 2, Labels: []*models.Label{{Name: "bug"}}},
				{Index: 3, Labels: []*models.Label{}},
			},
			hasLabel:    "ready-to-review",
			expectedLen: 1,
		},
		{
			name: "filter by missing-label only",
			prs: []*models.PullRequest{
				{Index: 1, Labels: []*models.Label{{Name: "merged"}}},
				{Index: 2, Labels: []*models.Label{{Name: "ready-to-review"}}},
			},
			missingLabel: "merged",
			expectedLen:  1,
		},
		{
			name: "filter by both has-label and missing-label",
			prs: []*models.PullRequest{
				{Index: 1, Labels: []*models.Label{{Name: "ready-to-review"}, {Name: "bug"}}},
				{Index: 2, Labels: []*models.Label{{Name: "ready-to-review"}, {Name: "merged"}}},
				{Index: 3, Labels: []*models.Label{{Name: "bug"}}},
			},
			hasLabel:     "ready-to-review",
			missingLabel: "merged",
			expectedLen:  1,
		},
		{
			name: "no filters returns all",
			prs: []*models.PullRequest{
				{Index: 1, Labels: []*models.Label{{Name: "bug"}}},
				{Index: 2, Labels: []*models.Label{{Name: "feature"}}},
			},
			expectedLen: 2,
		},
		{
			name:         "empty list returns empty",
			prs:          []*models.PullRequest{},
			hasLabel:     "any-label",
			missingLabel: "",
			expectedLen:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterPRsByLabels(tt.prs, tt.hasLabel, tt.missingLabel)
			if len(result) != tt.expectedLen {
				t.Errorf("expected %d PRs, got %d", tt.expectedLen, len(result))
			}
		})
	}
}

func TestFilterPRsByMergeable(t *testing.T) {
	tests := []struct {
		name        string
		prs         []*models.PullRequest
		expectedLen int
	}{
		{
			name: "filters only mergeable and not merged",
			prs: []*models.PullRequest{
				{Index: 1, Mergeable: true, HasMerged: false},
				{Index: 2, Mergeable: false, HasMerged: false},
				{Index: 3, Mergeable: true, HasMerged: true},
				{Index: 4, Mergeable: false, HasMerged: true},
			},
			expectedLen: 1,
		},
		{
			name:        "empty list returns empty",
			prs:         []*models.PullRequest{},
			expectedLen: 0,
		},
		{
			name: "all mergeable returns all",
			prs: []*models.PullRequest{
				{Index: 1, Mergeable: true, HasMerged: false},
				{Index: 2, Mergeable: true, HasMerged: false},
			},
			expectedLen: 2,
		},
		{
			name: "none mergeable returns empty",
			prs: []*models.PullRequest{
				{Index: 1, Mergeable: false, HasMerged: false},
				{Index: 2, Mergeable: true, HasMerged: true},
			},
			expectedLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterPRsByMergeable(tt.prs)
			if len(result) != tt.expectedLen {
				t.Errorf("expected %d PRs, got %d", tt.expectedLen, len(result))
			}
		})
	}
}
