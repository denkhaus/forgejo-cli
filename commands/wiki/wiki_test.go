package wiki

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestWikiCommand(t *testing.T) {
	cmd := Command()
	require.Equal(t, "wiki", cmd.Name)
	require.Len(t, cmd.Commands, 5)

	names := map[string]bool{}
	for _, sub := range cmd.Commands {
		names[sub.Name] = true
	}
	require.True(t, names["list"])
	require.True(t, names["get"])
	require.True(t, names["create"])
	require.True(t, names["update"])
	require.True(t, names["delete"])
}

func TestDoGetWikiPage(t *testing.T) {
	tests := []struct {
		name      string
		pageName  string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:     "successfully gets wiki page",
			pageName: "PageName",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().GetWikiPage("owner", "repo", "PageName").Return(&models.WikiPage{Title: "PageName"}, nil)
			},
			wantErr: false,
		},
		{
			name:     "returns error on service failure",
			pageName: "PageName",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().GetWikiPage("owner", "repo", "PageName").Return(nil, errors.New("not found"))
			},
			wantErr: true,
		},
		{
			name:     "handles page with special characters",
			pageName: "Page-With-Special_Chars.123",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().GetWikiPage("owner", "repo", "Page-With-Special_Chars.123").Return(&models.WikiPage{Title: "Page-With-Special_Chars.123"}, nil)
			},
			wantErr: false,
		},
		{
			name:     "handles page with unicode characters",
			pageName: "页面名称",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().GetWikiPage("owner", "repo", "页面名称").Return(&models.WikiPage{Title: "页面名称"}, nil)
			},
			wantErr: false,
		},
		{
			name:     "handles empty page name",
			pageName: "",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().GetWikiPage("owner", "repo", "").Return(nil, errors.New("empty page name"))
			},
			wantErr: true,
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

			err := doGetWikiPage(mockOut, mockSvc, "owner", "repo", tt.pageName)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestDoDeleteWikiPage(t *testing.T) {
	tests := []struct {
		name      string
		pageName  string
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:     "successfully deletes wiki page",
			pageName: "PageName",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DeleteWikiPage("owner", "repo", "PageName").Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "returns error on service failure",
			pageName: "PageName",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DeleteWikiPage("owner", "repo", "PageName").Return(errors.New("delete failed"))
			},
			wantErr: true,
		},
		{
			name:     "handles page with special characters",
			pageName: "Page-With-Special_Chars.123",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DeleteWikiPage("owner", "repo", "Page-With-Special_Chars.123").Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "handles page not found error",
			pageName: "NonExistentPage",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DeleteWikiPage("owner", "repo", "NonExistentPage").Return(errors.New("page not found"))
			},
			wantErr: true,
		},
		{
			name:     "handles unauthorized deletion",
			pageName: "ProtectedPage",
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().DeleteWikiPage("owner", "repo", "ProtectedPage").Return(errors.New("unauthorized"))
			},
			wantErr: true,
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
				mockOut.EXPECT().PrintSuccess(gomock.Any()).Return(nil)
			} else {
				mockOut.EXPECT().PrintError(gomock.Any()).Return(nil)
			}

			err := doDeleteWikiPage(mockOut, mockSvc, "owner", "repo", tt.pageName)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
