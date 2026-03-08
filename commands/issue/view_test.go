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
				m := data.(shared.IssueViewResponse)
				assert.Equal(t, int64(1), m.Num)
				assert.Equal(t, "Test Issue", m.Title)
				assert.Equal(t, "open", m.State)
				assert.Equal(t, "testuser", m.Author)
				assert.Equal(t, "Test body", m.Body)
				assert.Nil(t, m.Comments)
				assert.Nil(t, m.Dependencies)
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
				m := data.(shared.IssueViewResponse)
				assert.NotNil(t, m.Comments)
				assert.Len(t, m.Comments, 2)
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
				m := data.(shared.IssueViewResponse)
				assert.NotNil(t, m.Dependencies)
				assert.Equal(t, []int64{2, 3}, m.Dependencies.BlockedBy)
				assert.Equal(t, []int64{4}, m.Dependencies.Blocking)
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
				m := data.(shared.IssueViewResponse)
				assert.NotNil(t, m.Labels)
				assert.Contains(t, m.Labels, "bug")
				assert.Contains(t, m.Labels, "priority")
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
