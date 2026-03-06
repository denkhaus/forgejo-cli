package issue

import (
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestViewCmd(t *testing.T) {
	t.Run("command definition", func(t *testing.T) {
		cmd := ViewCmd()
		assert.Equal(t, "view", cmd.Name)
		assert.Equal(t, "<issue-number>", cmd.ArgsUsage)
		assert.Len(t, cmd.Flags, 3) // repo flag + with-comments + with-deps
	})
}

func TestViewAction(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockForgejoService(ctrl)
	mockOutput := mocks.NewMockOutputService(ctrl)

	t.Run("view issue without comments or deps", func(t *testing.T) {
		mockSvc.EXPECT().
			GetIssueDetailed("owner", "repo", int64(1), false, false).
			Return(&shared.IssueDetailed{
				Issue: &models.Issue{
					Index: 1,
					Title: "Test Issue",
					State: models.StateType(forgejo_sdk.StateOpen),
					Body:  "Test body",
					User:  &models.User{UserName: "testuser"},
				},
			}, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			DoAndReturn(func(data any) error {
				m := data.(map[string]any)
				assert.Equal(t, int64(1), m["num"])
				assert.Equal(t, "Test Issue", m["title"])
				assert.Equal(t, "open", m["state"])
				assert.Equal(t, "testuser", m["author"])
				assert.Equal(t, "Test body", m["body"])
				assert.NotContains(t, m, "comments")
				assert.NotContains(t, m, "deps")
				return nil
			})

		// Test the helper function directly
		err := printIssueView(mockOutput, mockSvc, "owner", "repo", 1, false, false)
		assert.NoError(t, err)
	})

	t.Run("view issue with comments", func(t *testing.T) {
		mockSvc.EXPECT().
			GetIssueDetailed("owner", "repo", int64(1), true, false).
			Return(&shared.IssueDetailed{
				Issue: &models.Issue{
					Index: 1,
					Title: "Test Issue",
					State: models.StateType(forgejo_sdk.StateOpen),
					Body:  "Test body",
					User:  &models.User{UserName: "testuser"},
				},
				Comments: []*models.Comment{
					{ID: 1, Body: "First comment"},
					{ID: 2, Body: "Second comment"},
				},
			}, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			DoAndReturn(func(data any) error {
				m := data.(map[string]any)
				assert.Contains(t, m, "comments")
				comments := m["comments"].([]*models.Comment)
				assert.Len(t, comments, 2)
				return nil
			})

		err := printIssueView(mockOutput, mockSvc, "owner", "repo", 1, true, false)
		assert.NoError(t, err)
	})

	t.Run("view issue with deps", func(t *testing.T) {
		mockSvc.EXPECT().
			GetIssueDetailed("owner", "repo", int64(1), false, true).
			Return(&shared.IssueDetailed{
				Issue: &models.Issue{
					Index: 1,
					Title: "Test Issue",
					State: models.StateType(forgejo_sdk.StateOpen),
					Body:  "Test body",
					User:  &models.User{UserName: "testuser"},
				},
				Dependencies: &shared.Dependencies{
					BlockedBy: []int64{2, 3},
					Blocking:  []int64{4},
				},
			}, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			DoAndReturn(func(data any) error {
				m := data.(map[string]any)
				assert.Contains(t, m, "deps")
				deps := m["deps"].(*shared.Dependencies)
				assert.Equal(t, []int64{2, 3}, deps.BlockedBy)
				assert.Equal(t, []int64{4}, deps.Blocking)
				return nil
			})

		err := printIssueView(mockOutput, mockSvc, "owner", "repo", 1, false, true)
		assert.NoError(t, err)
	})

	t.Run("view issue with labels", func(t *testing.T) {
		mockSvc.EXPECT().
			GetIssueDetailed("owner", "repo", int64(1), false, false).
			Return(&shared.IssueDetailed{
				Issue: &models.Issue{
					Index: 1,
					Title: "Test Issue",
					State: models.StateType(forgejo_sdk.StateOpen),
					Body:  "Test body",
					User:  &models.User{UserName: "testuser"},
					Labels: []*models.Label{
						{Name: "bug"},
						{Name: "priority"},
					},
				},
			}, nil)

		mockOutput.EXPECT().
			Print(gomock.Any()).
			DoAndReturn(func(data any) error {
				m := data.(map[string]any)
				assert.Contains(t, m, "labels")
				labels := m["labels"].([]string)
				assert.Contains(t, labels, "bug")
				assert.Contains(t, labels, "priority")
				return nil
			})

		err := printIssueView(mockOutput, mockSvc, "owner", "repo", 1, false, false)
		assert.NoError(t, err)
	})

	t.Run("view issue API error", func(t *testing.T) {
		mockSvc.EXPECT().
			GetIssueDetailed("owner", "repo", int64(1), false, false).
			Return(nil, assert.AnError)

		mockOutput.EXPECT().
			PrintError(assert.AnError)

		err := printIssueView(mockOutput, mockSvc, "owner", "repo", 1, false, false)
		assert.Error(t, err)
	})
}
