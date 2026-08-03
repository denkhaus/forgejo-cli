package actions

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	forgejo_sdk "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2"
	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type zipEntry struct {
	name    string
	content string
}

// makeLogsZip builds an in-memory run-logs ZIP with the given entries (in order).
func makeLogsZip(t *testing.T, entries []zipEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		require.NoError(t, err)
		_, err = w.Write([]byte(e.content))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

// makeUnreadableEntryZip builds a ZIP whose single entry has an unsupported
// compression method patched into its headers, so f.Open() fails on read —
// exercising printRunLogsZip's unreadable-entry surfacing.
func makeUnreadableEntryZip(t *testing.T, name, content string) []byte {
	t.Helper()
	data := makeLogsZip(t, []zipEntry{{name: name, content: content}})
	patchMethod := func(sig []byte, off int) {
		idx := bytes.Index(data, sig)
		require.NotEqualf(t, -1, idx, "zip signature %x not found", sig)
		data[idx+off] = 0x63 // method 99 (unsupported), little-endian
		data[idx+off+1] = 0x00
	}
	patchMethod([]byte{0x50, 0x4b, 0x01, 0x02}, 10) // central-directory header: method at +10
	patchMethod([]byte{0x50, 0x4b, 0x03, 0x04}, 8)  // local-file header: method at +8
	return data
}

func TestPrintRunLogsZip(t *testing.T) {
	t.Run("prints log entries and surfaces markers", func(t *testing.T) {
		body := makeLogsZip(t, []zipEntry{
			{name: "build-2943-attempt-1.log", content: "Compiling...\nDone\n"},
			{name: "test-2944-attempt-1.MISSING", content: "job has not been executed yet\n"},
		})
		var out bytes.Buffer
		require.NoError(t, printRunLogsZip(&out, body))

		s := out.String()
		assert.Contains(t, s, "===== build-2943-attempt-1.log =====")
		assert.Contains(t, s, "Compiling...")
		assert.Contains(t, s, "Done")
		assert.Contains(t, s, "[test-2944-attempt-1.MISSING] job has not been executed yet")
		assert.NotContains(t, s, "no logs yet") // a .log entry existed
	})

	t.Run("all-marker ZIP reports no logs yet", func(t *testing.T) {
		body := makeLogsZip(t, []zipEntry{
			{name: "build-1-attempt-1.MISSING", content: "logs have been cleaned up\n"},
		})
		var out bytes.Buffer
		require.NoError(t, printRunLogsZip(&out, body))
		assert.Contains(t, out.String(), "[build-1-attempt-1.MISSING] logs have been cleaned up")
		assert.Contains(t, out.String(), "(no logs yet")
	})

	t.Run("non-.log content entry counts as a printed log", func(t *testing.T) {
		body := makeLogsZip(t, []zipEntry{{name: "notes.txt", content: "sidebar\n"}})
		var out bytes.Buffer
		require.NoError(t, printRunLogsZip(&out, body))
		assert.Contains(t, out.String(), "===== notes.txt =====")
		assert.Contains(t, out.String(), "sidebar")
		assert.NotContains(t, out.String(), "no logs yet")
	})

	t.Run("unreadable entry is surfaced inline", func(t *testing.T) {
		body := makeUnreadableEntryZip(t, "build-1-attempt-1.log", "x")
		var out bytes.Buffer
		require.NoError(t, printRunLogsZip(&out, body))
		s := out.String()
		assert.Contains(t, s, "[build-1-attempt-1.log] (unreadable:")
		assert.NotContains(t, s, "===== build-1-attempt-1.log =====") // not rendered as a normal entry
	})

	t.Run("invalid zip body errors", func(t *testing.T) {
		var out bytes.Buffer
		err := printRunLogsZip(&out, []byte("not a zip"))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "parsing run-logs ZIP")
	})
}

func TestDoGetActionRunLogs(t *testing.T) {
	zipBytes := makeLogsZip(t, []zipEntry{{name: "build-1-attempt-1.log", content: "hello\n"}})

	t.Run("print mode extracts logs to stdout", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListActionRuns("owner", "repo", gomock.Cond(func(o forgejo_sdk.ListActionRunsOption) bool {
			return o.RunNumber == 1
		})).Return([]*models.ActionRun{{ID: 99, Index: 1}}, nil)
		svc.EXPECT().GetActionRunLogs("owner", "repo", int64(99)).
			Return(io.NopCloser(bytes.NewReader(zipBytes)), nil)

		stdout := testutil.CaptureStdout(t, func() {
			err := doGetActionRunLogs(out, svc, "owner", "repo", 1, "")
			require.NoError(t, err)
		})
		assert.Contains(t, stdout, "===== build-1-attempt-1.log =====")
		assert.Contains(t, stdout, "hello")
	})

	t.Run("save mode writes the raw ZIP", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)

		svc.EXPECT().ListActionRuns("owner", "repo", gomock.Cond(func(o forgejo_sdk.ListActionRunsOption) bool {
			return o.RunNumber == 1
		})).Return([]*models.ActionRun{{ID: 99, Index: 1}}, nil)
		svc.EXPECT().GetActionRunLogs("owner", "repo", int64(99)).
			Return(io.NopCloser(bytes.NewReader(zipBytes)), nil)

		dir := t.TempDir()
		path := filepath.Join(dir, "run.zip")
		require.NoError(t, doGetActionRunLogs(out, svc, "owner", "repo", 1, path))

		got, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, zipBytes, got) // raw bytes, verbatim
	})

	t.Run("returns error on resolve failure", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)
		svc.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).Return(nil, io.EOF)
		out.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doGetActionRunLogs(out, svc, "owner", "repo", 1, "")
		require.Error(t, err)
	})

	t.Run("returns error on GetActionRunLogs failure", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)
		svc.EXPECT().ListActionRuns("owner", "repo", gomock.Any()).
			Return([]*models.ActionRun{{ID: 99, Index: 1}}, nil)
		svc.EXPECT().GetActionRunLogs("owner", "repo", int64(99)).Return(nil, io.EOF)
		out.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doGetActionRunLogs(out, svc, "owner", "repo", 1, "")
		require.Error(t, err)
	})
}

func TestDoGetActionJobLogs(t *testing.T) {
	t.Run("streams job log to stdout", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)
		svc.EXPECT().GetActionJobLogs("owner", "repo", int64(55), int64(0)).
			Return(io.NopCloser(bytes.NewReader([]byte("step 1 ok\nstep 2 ok\n"))), nil)

		stdout := testutil.CaptureStdout(t, func() {
			err := doGetActionJobLogs(out, svc, "owner", "repo", 55, 0)
			require.NoError(t, err)
		})
		assert.Contains(t, stdout, "step 1 ok")
		assert.Contains(t, stdout, "step 2 ok")
	})

	t.Run("returns error on GetActionJobLogs failure", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		svc := mocks.NewMockForgejoService(ctrl)
		out := mocks.NewMockOutputService(ctrl)
		svc.EXPECT().GetActionJobLogs("owner", "repo", int64(55), int64(2)).Return(nil, io.EOF)
		out.EXPECT().PrintError(gomock.Any()).Return(nil)

		err := doGetActionJobLogs(out, svc, "owner", "repo", 55, 2)
		require.Error(t, err)
	})
}

func TestValidateLogsFlags(t *testing.T) {
	tests := []struct {
		name     string
		jobID    int64
		attempt  int64
		savePath string
		narg     int
		firstArg string
		wantErr  bool
		wantJob  int64 // expected mode.jobID (0 = run-level)
		wantRun  int64 // expected mode.runNumber
	}{
		{name: "job mode alone", jobID: 5, wantJob: 5},
		{name: "job mode with attempt", jobID: 5, attempt: 2, wantJob: 5},
		{name: "run-level mode", narg: 1, firstArg: "5", wantRun: 5},
		{name: "run-level with --save", narg: 1, firstArg: "5", savePath: "x.zip", wantRun: 5},
		{name: "--job + --save rejected", jobID: 5, savePath: "x.zip", wantErr: true},
		{name: "--job + positional rejected", jobID: 5, narg: 1, firstArg: "99", wantErr: true},
		{name: "--attempt without --job rejected", attempt: 2, narg: 1, firstArg: "5", wantErr: true},
		{name: "no run-number and no --job rejected", wantErr: true},
		{name: "invalid run-number rejected", narg: 1, firstArg: "abc", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mode, err := validateLogsFlags(tt.jobID, tt.attempt, tt.savePath, tt.narg, tt.firstArg)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantJob, mode.jobID)
			assert.Equal(t, tt.wantRun, mode.runNumber)
		})
	}
}
