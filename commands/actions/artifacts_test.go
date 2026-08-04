package actions

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
	"testing/iotest"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/denkhaus/forgejo-cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestDoListActionArtifacts(t *testing.T) {
	t.Run("lists repo-scoped artifacts", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		arts := []*models.ActionArtifact{{ID: 1, Name: "build", SizeInBytes: 1024, RunID: 9}}
		svc.EXPECT().ListActionArtifacts("owner", "repo", gomock.Any()).Return(arts, nil)
		out.EXPECT().PrintActionArtifacts(arts).Return(nil)

		require.NoError(t, doListActionArtifacts(out, svc, "owner", "repo", 1, 10, false, ""))
	})

	t.Run("returns error on list failure", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)
		svc.EXPECT().ListActionArtifacts("owner", "repo", gomock.Any()).Return(nil, io.EOF)
		out.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doListActionArtifacts(out, svc, "owner", "repo", 1, 10, false, "")
		require.Error(t, err)
	})

	t.Run("fetchAll paginates across multiple pages", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		// A full first page (pageSize items) forces PaginateAll to a second,
		// short page that terminates the loop.
		fullPage := make([]*models.ActionArtifact, shared.DefaultPaginationSize)
		for i := range fullPage {
			fullPage[i] = &models.ActionArtifact{ID: int64(i)}
		}
		gomock.InOrder(
			svc.EXPECT().ListActionArtifacts("owner", "repo", gomock.Cond(func(o forgejo_sdk.ListActionArtifactsOption) bool { return o.Page == 1 })).Return(fullPage, nil),
			svc.EXPECT().ListActionArtifacts("owner", "repo", gomock.Cond(func(o forgejo_sdk.ListActionArtifactsOption) bool { return o.Page == 2 })).Return([]*models.ActionArtifact{{ID: 999}}, nil),
		)
		out.EXPECT().PrintActionArtifacts(gomock.Any()).Return(nil)

		require.NoError(t, doListActionArtifacts(out, svc, "owner", "repo", 1, shared.DefaultPaginationSize, true, ""))
	})
}

func TestDoListActionRunArtifacts(t *testing.T) {
	t.Run("resolves run-number then lists run-scoped artifacts", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		// ResolveRunID lists runs filtered by run-number; first match's ID is used.
		svc.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
			Return([]*models.ActionRun{{ID: 99, Index: 1}}, nil)
		arts := []*models.ActionArtifact{{ID: 5, Name: "out", RunID: 99}}
		svc.EXPECT().ListActionRunArtifacts("owner", "repo", int64(99), gomock.Any()).Return(arts, nil)
		out.EXPECT().PrintActionArtifacts(arts).Return(nil)

		require.NoError(t, doListActionRunArtifacts(out, svc, "owner", "repo", 1, 1, 10, false, ""))
	})

	t.Run("returns error on resolve failure", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)
		svc.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).Return(nil, io.EOF)
		out.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doListActionRunArtifacts(out, svc, "owner", "repo", 1, 1, 10, false, "")
		require.Error(t, err)
	})

	t.Run("fetchAll paginates across multiple pages", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		// ResolveRunID lists runs filtered by run-number; first match's id is used.
		svc.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
			Return([]*models.ActionRun{{ID: 99, Index: 1}}, nil)
		fullPage := make([]*models.ActionArtifact, shared.DefaultPaginationSize)
		for i := range fullPage {
			fullPage[i] = &models.ActionArtifact{ID: int64(i), RunID: 99}
		}
		gomock.InOrder(
			svc.EXPECT().ListActionRunArtifacts("owner", "repo", int64(99), gomock.Cond(func(o forgejo_sdk.ListActionArtifactsOption) bool { return o.Page == 1 })).Return(fullPage, nil),
			svc.EXPECT().ListActionRunArtifacts("owner", "repo", int64(99), gomock.Cond(func(o forgejo_sdk.ListActionArtifactsOption) bool { return o.Page == 2 })).Return([]*models.ActionArtifact{{ID: 999, RunID: 99}}, nil),
		)
		out.EXPECT().PrintActionArtifacts(gomock.Any()).Return(nil)

		require.NoError(t, doListActionRunArtifacts(out, svc, "owner", "repo", 1, 1, shared.DefaultPaginationSize, true, ""))
	})
}

func TestDoViewActionArtifact(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		a := &models.ActionArtifact{ID: 42, Name: "build"}
		svc.EXPECT().GetActionArtifact("owner", "repo", int64(42)).Return(a, nil)
		out.EXPECT().PrintActionArtifacts([]*models.ActionArtifact{a}).Return(nil)

		require.NoError(t, doViewActionArtifact(out, svc, "owner", "repo", 42))
	})

	t.Run("returns error on get failure", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)
		svc.EXPECT().GetActionArtifact("owner", "repo", int64(42)).Return(nil, io.EOF)
		out.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doViewActionArtifact(out, svc, "owner", "repo", 42)
		require.Error(t, err)
	})
}

func TestDoDownloadActionArtifact(t *testing.T) {
	t.Run("streams the artifact ZIP to stdout", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)
		body := []byte("PK ZIPBYTES")
		svc.EXPECT().DownloadActionArtifact("owner", "repo", int64(42)).
			Return(io.NopCloser(bytes.NewReader(body)), nil)

		stdout := testutil.CaptureStdout(t, func() {
			err := doDownloadActionArtifact(out, svc, "owner", "repo", 42, "")
			require.NoError(t, err)
		})
		assert.Equal(t, string(body), stdout)
	})

	t.Run("writes the artifact ZIP to --out path", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)
		body := []byte("PK ZIPBYTES")
		svc.EXPECT().DownloadActionArtifact("owner", "repo", int64(42)).
			Return(io.NopCloser(bytes.NewReader(body)), nil)

		path := filepath.Join(t.TempDir(), "artifact.zip")
		require.NoError(t, doDownloadActionArtifact(out, svc, "owner", "repo", 42, path))

		got, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, body, got) // raw bytes, verbatim
	})

	t.Run("returns error on download failure", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)
		svc.EXPECT().DownloadActionArtifact("owner", "repo", int64(42)).Return(nil, io.EOF)
		out.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doDownloadActionArtifact(out, svc, "owner", "repo", 42, "")
		require.Error(t, err)
	})

	t.Run("removes the --out file when the stream fails", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)
		svc.EXPECT().DownloadActionArtifact("owner", "repo", int64(42)).
			Return(io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF)), nil)
		out.EXPECT().PrintError(gomock.Any()).Return(nil)

		path := filepath.Join(t.TempDir(), "partial.zip")
		err := doDownloadActionArtifact(out, svc, "owner", "repo", 42, path)
		require.Error(t, err)
		_, statErr := os.Stat(path)
		assert.True(t, os.IsNotExist(statErr), "partial --out file should be removed on stream failure")
	})
}

func TestDoDeleteActionArtifact(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().DeleteActionArtifact("owner", "repo", int64(42)).Return(nil)
		out.EXPECT().PrintSuccess(gomock.Any()).Return(nil)

		require.NoError(t, doDeleteActionArtifact(out, svc, "owner", "repo", 42))
	})

	t.Run("returns error on delete failure", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)
		svc.EXPECT().DeleteActionArtifact("owner", "repo", int64(42)).Return(io.EOF)
		out.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doDeleteActionArtifact(out, svc, "owner", "repo", 42)
		require.Error(t, err)
	})
}
