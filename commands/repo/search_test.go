package repo

import (
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestSearchCmd(t *testing.T) {
	cmd := SearchCmd()
	assert.Equal(t, "search", cmd.Name)
	assert.Equal(t, []string{"find"}, cmd.Aliases)

	names := map[string]bool{}
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			names[n] = true
		}
	}
	assert.True(t, names["query"])
	assert.True(t, names["topic"])
	assert.True(t, names["private"])
	assert.True(t, names["limit"])
}

func TestPerformSearchRepos(t *testing.T) {
	t.Run("success by keyword", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedRepos := []*models.Repository{
			{ID: 1, Name: "golang-cli"},
			{ID: 2, Name: "python-tools"},
		}

		mockSvc.EXPECT().
			SearchRepos(gomock.Any()).
			Return(expectedRepos, nil)
		mockOutput.EXPECT().PrintRepos(expectedRepos).Return(nil)

		err := performSearchRepos(mockOutput, mockSvc, "cli", "", false, 1, 10)
		assert.NoError(t, err)
	})

	t.Run("success by topic", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedRepos := []*models.Repository{
			{ID: 1, Name: "web-framework"},
		}

		mockSvc.EXPECT().
			SearchRepos(gomock.Any()).
			Return(expectedRepos, nil)
		mockOutput.EXPECT().PrintRepos(expectedRepos).Return(nil)

		err := performSearchRepos(mockOutput, mockSvc, "", "golang", false, 1, 10)
		assert.NoError(t, err)
	})

	t.Run("success private filter", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		expectedRepos := []*models.Repository{
			{ID: 1, Name: "private-repo", Private: true},
		}

		mockSvc.EXPECT().
			SearchRepos(gomock.Any()).
			Return(expectedRepos, nil)
		mockOutput.EXPECT().PrintRepos(expectedRepos).Return(nil)

		err := performSearchRepos(mockOutput, mockSvc, "api", "", true, 1, 10)
		assert.NoError(t, err)
	})

	t.Run("service error - returns error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)

		mockSvc.EXPECT().
			SearchRepos(gomock.Any()).
			Return(nil, assert.AnError)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := performSearchRepos(mockOutput, mockSvc, "test", "", false, 1, 10)
		assert.Error(t, err)
	})
}
