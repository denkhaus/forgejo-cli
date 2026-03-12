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
		assert.Len(t, cmd.Flags, 4) // repo flag + with-comments + with-deps + output
	})

	t.Run("has output flag", func(t *testing.T) {
		cmd := ViewCmd()
		found := false
		for _, flag := range cmd.Flags {
			if flag.Names()[0] == "output" {
				found = true
				break
			}
		}
		assert.True(t, found, "view command should have --output flag")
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
			PrintIssueView(gomock.Any()).
			DoAndReturn(func(data shared.IssueViewResponse) error {
				assert.Equal(t, int64(1), data.Num)
				assert.Equal(t, "Test Issue", data.Title)
				assert.Equal(t, "open", data.State)
				assert.Equal(t, "testuser", data.Author)
				assert.Equal(t, "Test body", data.Body)
				assert.Nil(t, data.Comments)
				assert.Nil(t, data.Dependencies)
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
			PrintIssueView(gomock.Any()).
			DoAndReturn(func(data shared.IssueViewResponse) error {
				assert.NotNil(t, data.Comments)
				assert.Len(t, data.Comments, 2)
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
			PrintIssueView(gomock.Any()).
			DoAndReturn(func(data shared.IssueViewResponse) error {
				assert.NotNil(t, data.Dependencies)
				assert.Equal(t, []int64{2, 3}, data.Dependencies.BlockedBy)
				assert.Equal(t, []int64{4}, data.Dependencies.Blocking)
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
			PrintIssueView(gomock.Any()).
			DoAndReturn(func(data shared.IssueViewResponse) error {
				assert.NotNil(t, data.Labels)
				assert.Contains(t, data.Labels, "bug")
				assert.Contains(t, data.Labels, "priority")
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
