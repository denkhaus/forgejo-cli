package wiki

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestDoUpdateWikiPage(t *testing.T) {
	tests := []struct {
		name      string
		title     string
		content   string
		message   string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:    "successfully updates wiki page",
			title:   "UpdatedTitle",
			content: "Updated content",
			message: "Update commit",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().UpdateWikiPage("owner", "repo", "PageName", gomock.Any()).Return(&models.WikiPage{Title: "UpdatedTitle"}, nil)
			},
			wantErr: false,
		},
		{
			name:    "returns error on service failure",
			title:   "UpdatedTitle",
			content: "Updated content",
			message: "Update commit",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().UpdateWikiPage("owner", "repo", "PageName", gomock.Any()).Return(nil, errors.New("update failed"))
			},
			wantErr: true,
		},
		{
			name:    "updates with empty title (keeps existing)",
			title:   "",
			content: "New content",
			message: "Update content only",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().UpdateWikiPage("owner", "repo", "PageName", gomock.Any()).Return(&models.WikiPage{Title: "OriginalTitle"}, nil)
			},
			wantErr: false,
		},
		{
			name:    "updates with empty content (keeps existing)",
			title:   "NewTitle",
			content: "",
			message: "Update title only",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().UpdateWikiPage("owner", "repo", "PageName", gomock.Any()).Return(&models.WikiPage{Title: "NewTitle"}, nil)
			},
			wantErr: false,
		},
		{
			name:    "updates with special characters in title",
			title:   "New-Title_123.With.Chars",
			content: "Content",
			message: "Message",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().UpdateWikiPage("owner", "repo", "PageName", gomock.Any()).Return(&models.WikiPage{Title: "New-Title_123.With.Chars"}, nil)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockSvc := mocks.NewMockForgejoService(ctrl)
			mockOut := mocks.NewMockOutputService(ctrl)

			tt.setupMock(mockSvc)

			if !tt.wantErr {
				mockOut.EXPECT().Print(gomock.Any()).Return(nil)
			} else {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			}

			err := doUpdateWikiPage(mockOut, mockSvc, "owner", "repo", "PageName", tt.title, tt.content, tt.message)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// Test the error path separately
func TestDoUpdateWikiPageErrors(t *testing.T) {
	t.Run("handles page not found error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOut := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().UpdateWikiPage("owner", "repo", "NonExistentPage", gomock.Any()).Return(nil, errors.New("page not found"))
		mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doUpdateWikiPage(mockOut, mockSvc, "owner", "repo", "NonExistentPage", "UpdatedTitle", "Updated content", "Update commit")
		require.Error(t, err)
	})
}

func TestUpdateCmd(t *testing.T) {
	cmd := UpdateCmd()
	require.Equal(t, "update", cmd.Name)
	require.Equal(t, "<page-name>", cmd.ArgsUsage)
	require.Contains(t, cmd.Aliases, "edit")
}
