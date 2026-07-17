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

func TestPerformCreateRelease(t *testing.T) {
	t.Run("creates release successfully", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedRelease := defaultRelease(1, "v1.0.0")

		mockSvc.EXPECT().
			CreateRelease("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.CreateReleaseOption) (*models.Release, error) {
				require.Equal(t, "v1.0.0", opts.TagName)
				require.Equal(t, "First release", opts.Title)
				require.Equal(t, "main", opts.Target)
				return expectedRelease, nil
			})

		opts := forgejo_sdk.CreateReleaseOption{
			TagName: "v1.0.0",
			Title:   "First release",
			Note:    "Release notes",
			Target:  "main",
		}

		err := performCreateRelease(mockOutput, mockSvc, "owner", "repo", opts)
		require.NoError(t, err)
	})

	t.Run("creates draft release", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedRelease := defaultRelease(2, "v2.0.0")
		expectedRelease.IsDraft = true

		mockSvc.EXPECT().
			CreateRelease("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.CreateReleaseOption) (*models.Release, error) {
				require.True(t, opts.IsDraft)
				return expectedRelease, nil
			})

		opts := forgejo_sdk.CreateReleaseOption{
			TagName: "v2.0.0",
			Title:   "Draft release",
			IsDraft: true,
		}

		err := performCreateRelease(mockOutput, mockSvc, "owner", "repo", opts)
		require.NoError(t, err)
	})

	t.Run("creates prerelease", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().Print(gomock.Any()).Return(nil)

		expectedRelease := defaultRelease(3, "v3.0.0-beta")
		expectedRelease.IsPrerelease = true

		mockSvc.EXPECT().
			CreateRelease("owner", "repo", gomock.Any()).
			DoAndReturn(func(_, _ string, opts forgejo_sdk.CreateReleaseOption) (*models.Release, error) {
				require.True(t, opts.IsPrerelease)
				return expectedRelease, nil
			})

		opts := forgejo_sdk.CreateReleaseOption{
			TagName:      "v3.0.0-beta",
			Title:        "Beta release",
			IsPrerelease: true,
		}

		err := performCreateRelease(mockOutput, mockSvc, "owner", "repo", opts)
		require.NoError(t, err)
	})

	t.Run("propagates API errors", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockSvc := mocks.NewMockForgejoService(ctrl)
		mockOutput := mocks.NewMockOutputService(ctrl)
		mockOutput.EXPECT().PrintError(gomock.Any()).Return(nil)

		mockSvc.EXPECT().
			CreateRelease("owner", "repo", gomock.Any()).
			Return(nil, errors.New("API error"))

		opts := forgejo_sdk.CreateReleaseOption{TagName: "v1.0.0"}

		err := performCreateRelease(mockOutput, mockSvc, "owner", "repo", opts)
		require.Error(t, err)
	})
}
