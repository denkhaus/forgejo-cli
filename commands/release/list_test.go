package release

import (
	"errors"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// defaultRelease creates a minimal release fixture.
func defaultRelease(id int64, tag string) *models.Release {
	return &models.Release{
		ID:      id,
		TagName: tag,
		Title:   "Release " + tag,
		Author:  &models.User{UserName: "testuser"},
	}
}

// newOutputMock creates a mock that expects PrintReleases.
func newOutputMock(ctrl *gomock.Controller) *mocks.MockOutputService {
	mockOutput := mocks.NewMockOutputService(ctrl)
	mockOutput.EXPECT().PrintReleases(gomock.Any()).Return(nil)
	return mockOutput
}

func TestPerformListReleases(t *testing.T) {
	t.Run("list releases successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := newOutputMock(ctrl)

		expectedReleases := []*models.Release{
			defaultRelease(1, "v1.0.0"),
			defaultRelease(2, "v2.0.0"),
		}

		mockSvc.EXPECT().
			ListReleases("owner", "repo", gomock.Any()).
			Return(expectedReleases, nil)

		err := performListReleases(mockOutput, mockSvc, "owner", "repo", 1, 10)
		require.NoError(t, err)
	})

	t.Run("handles empty release list", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := newOutputMock(ctrl)

		mockSvc.EXPECT().
			ListReleases("owner", "repo", gomock.Any()).
			Return([]*models.Release{}, nil)

		err := performListReleases(mockOutput, mockSvc, "owner", "repo", 1, 10)
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			ListReleases("owner", "repo", gomock.Any()).
			Return(nil, errors.New("API error"))

		err := performListReleases(mockOutput, mockSvc, "owner", "repo", 1, 10)
		require.Error(t, err)
	})

	t.Run("uses pagination options correctly", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := newOutputMock(ctrl)

		mockSvc.EXPECT().
			ListReleases("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.ListReleasesOptions) ([]*models.Release, error) {
				require.Equal(t, 2, opts.Page)
				require.Equal(t, 25, opts.PageSize)
				return []*models.Release{defaultRelease(1, "v1.0.0")}, nil
			})

		err := performListReleases(mockOutput, mockSvc, "owner", "repo", 2, 25)
		require.NoError(t, err)
	})
}
