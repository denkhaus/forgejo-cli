package issue

import (
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestFilterByLabels(t *testing.T) {
	tests := []struct {
		name         string
		issues       []*models.Issue
		hasLabel     string
		missingLabel string
		wantCount    int
	}{
		{
			name: "filter by has-label",
			issues: []*models.Issue{
				{Index: 1, Labels: []*models.Label{{Name: "bug"}}},
				{Index: 2, Labels: []*models.Label{{Name: "feature"}}},
				{Index: 3, Labels: []*models.Label{{Name: "bug", ID: 2}}},
			},
			hasLabel:  "bug",
			wantCount: 2,
		},
		{
			name: "filter by missing-label",
			issues: []*models.Issue{
				{Index: 1, Labels: []*models.Label{{Name: "bug"}}},
				{Index: 2, Labels: []*models.Label{{Name: "feature"}}},
				{Index: 3, Labels: []*models.Label{}},
			},
			missingLabel: "bug",
			wantCount:    2,
		},
		{
			name: "filter by both has-label and missing-label",
			issues: []*models.Issue{
				{Index: 1, Labels: []*models.Label{{Name: "bug"}, {Name: "priority"}}},
				{Index: 2, Labels: []*models.Label{{Name: "bug"}}},
				{Index: 3, Labels: []*models.Label{{Name: "feature"}, {Name: "priority"}}},
			},
			hasLabel:     "priority",
			missingLabel: "bug",
			wantCount:    1,
		},
		{
			name: "no filters returns all",
			issues: []*models.Issue{
				{Index: 1, Labels: []*models.Label{{Name: "bug"}}},
				{Index: 2, Labels: []*models.Label{{Name: "feature"}}},
			},
			wantCount: 2,
		},
		{
			name:      "empty issue list",
			issues:    []*models.Issue{},
			hasLabel:  "bug",
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterByLabels(tt.issues, tt.hasLabel, tt.missingLabel)
			assert.Len(t, result, tt.wantCount)
		})
	}
}

func TestFilterNoBlockers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)

	tests := []struct {
		name       string
		issues     []*models.Issue
		setupMocks func()
		wantCount  int
		wantErr    bool
	}{
		{
			name: "issue with no blockers",
			issues: []*models.Issue{
				{Index: 1},
				{Index: 2},
			},
			setupMocks: func() {
				mockSvc.EXPECT().
					ListIssueDependencies("owner", "repo", int64(1), gomock.Any()).
					Return([]*models.Issue{}, nil)
				mockSvc.EXPECT().
					ListIssueDependencies("owner", "repo", int64(2), gomock.Any()).
					Return([]*models.Issue{}, nil)
			},
			wantCount: 2,
		},
		{
			name: "issue with closed blocker",
			issues: []*models.Issue{
				{Index: 1},
			},
			setupMocks: func() {
				mockSvc.EXPECT().
					ListIssueDependencies("owner", "repo", int64(1), gomock.Any()).
					Return([]*models.Issue{{Index: 2, State: models.StateType(forgejo_sdk.StateClosed)}}, nil)
			},
			wantCount: 1,
		},
		{
			name: "issue with open blocker filtered out",
			issues: []*models.Issue{
				{Index: 1},
				{Index: 2},
			},
			setupMocks: func() {
				mockSvc.EXPECT().
					ListIssueDependencies("owner", "repo", int64(1), gomock.Any()).
					Return([]*models.Issue{{Index: 3, State: models.StateType(forgejo_sdk.StateOpen)}}, nil)
				mockSvc.EXPECT().
					ListIssueDependencies("owner", "repo", int64(2), gomock.Any()).
					Return([]*models.Issue{}, nil)
			},
			wantCount: 1,
		},
		{
			name: "API error",
			issues: []*models.Issue{
				{Index: 1},
			},
			setupMocks: func() {
				mockSvc.EXPECT().
					ListIssueDependencies("owner", "repo", int64(1), gomock.Any()).
					Return(nil, assert.AnError)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()

			result, err := filterNoBlockers(mockSvc, "owner", "repo", tt.issues)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, result, tt.wantCount)
			}
		})
	}
}

func TestFilterByAuthor(t *testing.T) {
	tests := []struct {
		name      string
		issues    []*models.Issue
		author    string
		wantCount int
	}{
		{
			name: "filter by existing author",
			issues: []*models.Issue{
				{Index: 1, User: &models.User{UserName: "alice"}},
				{Index: 2, User: &models.User{UserName: "bob"}},
				{Index: 3, User: &models.User{UserName: "alice"}},
			},
			author:    "alice",
			wantCount: 2,
		},
		{
			name: "filter by author with no matches",
			issues: []*models.Issue{
				{Index: 1, User: &models.User{UserName: "alice"}},
				{Index: 2, User: &models.User{UserName: "bob"}},
			},
			author:    "charlie",
			wantCount: 0,
		},
		{
			name: "issue with nil user",
			issues: []*models.Issue{
				{Index: 1, User: nil},
				{Index: 2, User: &models.User{UserName: "bob"}},
			},
			author:    "bob",
			wantCount: 1,
		},
		{
			name: "empty issue list",
			issues: []*models.Issue{
				{Index: 1, User: nil},
				{Index: 2, User: nil},
			},
			author:    "alice",
			wantCount: 0,
		},
		{
			name:      "empty list",
			issues:    []*models.Issue{},
			author:    "alice",
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterByAuthor(tt.issues, tt.author)
			assert.Len(t, result, tt.wantCount)
			if tt.wantCount > 0 {
				for _, issue := range result {
					if issue.User != nil {
						assert.Equal(t, tt.author, issue.User.UserName)
					}
				}
			}
		})
	}
}
