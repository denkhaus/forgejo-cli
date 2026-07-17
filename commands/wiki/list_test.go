package wiki

import (
	"errors"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestDoListWikiPages(t *testing.T) {
	tests := []struct {
		name      string
		page      int
		limit     int
		setupMock func(*mocks.MockForgejoService)
		wantErr   bool
	}{
		{
			name:  "successfully lists wiki pages",
			page:  1,
			limit: 10,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListWikiPages("owner", "repo", gomock.Any()).Return([]*models.WikiPageMetaData{{Title: "Page1"}, {Title: "Page2"}}, nil)
			},
			wantErr: false,
		},
		{
			name:  "returns error on service failure",
			page:  1,
			limit: 10,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListWikiPages("owner", "repo", gomock.Any()).Return(nil, errors.New("list failed"))
			},
			wantErr: true,
		},
		{
			name:  "handles empty wiki page list",
			page:  1,
			limit: 10,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListWikiPages("owner", "repo", gomock.Any()).Return([]*models.WikiPageMetaData{}, nil)
			},
			wantErr: false,
		},
		{
			name:  "handles nil wiki page list",
			page:  1,
			limit: 10,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListWikiPages("owner", "repo", gomock.Any()).Return(nil, nil)
			},
			wantErr: false,
		},
		{
			name:  "handles pagination",
			page:  2,
			limit: 25,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListWikiPages("owner", "repo", gomock.Any()).Return([]*models.WikiPageMetaData{{Title: "Page3"}}, nil)
			},
			wantErr: false,
		},
		{
			name:  "handles large limit",
			page:  1,
			limit: 100,
			setupMock: func(m *mocks.MockForgejoService) {
				m.EXPECT().ListWikiPages("owner", "repo", gomock.Any()).Return([]*models.WikiPageMetaData{{Title: "Page1"}}, nil)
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

			err := doListWikiPages(mockOut, mockSvc, "owner", "repo", tt.page, tt.limit)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
