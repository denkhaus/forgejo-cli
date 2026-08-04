package wiki

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCreateCmdContentFileFlag(t *testing.T) {
	names := map[string]bool{}
	for _, f := range CreateCmd().Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	require.True(t, names["content-file"], "create: --content-file flag must be registered")
}

func TestUpdateCmdContentFileFlag(t *testing.T) {
	names := map[string]bool{}
	for _, f := range UpdateCmd().Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	require.True(t, names["content-file"], "update: --content-file flag must be registered")
}

func TestDoCreateWikiPage(t *testing.T) {
	tests := []struct {
		name      string
		title     string
		content   string
		message   string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:    "successfully creates wiki page",
			title:   "NewPage",
			content: "Page content",
			message: "Initial commit",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().CreateWikiPage("owner", "repo", gomock.Any()).Return(&models.WikiPage{Title: "NewPage"}, nil)
			},
			wantErr: false,
		},
		{
			name:    "returns error on service failure",
			title:   "NewPage",
			content: "Page content",
			message: "Initial commit",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().CreateWikiPage("owner", "repo", gomock.Any()).Return(nil, errors.New("create failed"))
			},
			wantErr: true,
		},
		{
			name:    "creates wiki page with empty content",
			title:   "EmptyPage",
			content: "",
			message: "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().CreateWikiPage("owner", "repo", gomock.Any()).Return(&models.WikiPage{Title: "EmptyPage"}, nil)
			},
			wantErr: false,
		},
		{
			name:    "creates wiki page with special characters",
			title:   "Page-With-Special_Chars.123",
			content: "Content with **markdown** and <html>",
			message: "Commit with emoji 🎉",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().CreateWikiPage("owner", "repo", gomock.Any()).Return(&models.WikiPage{Title: "Page-With-Special_Chars.123"}, nil)
			},
			wantErr: false,
		},
		{
			name:    "handles large content",
			title:   "LargePage",
			content: string(make([]byte, 100000)), // 100KB content
			message: "Large page commit",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().CreateWikiPage("owner", "repo", gomock.Any()).Return(&models.WikiPage{Title: "LargePage"}, nil)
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

			err := doCreateWikiPage(mockOut, mockSvc, "owner", "repo", tt.title, tt.content, tt.message)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
