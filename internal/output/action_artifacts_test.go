package output

import (
	"bytes"
	"os"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintActionArtifacts(t *testing.T) {
	tests := []struct {
		name      string
		artifacts []*models.ActionArtifact
		format    Format
		check     func(t *testing.T, out string)
	}{
		{
			name: "list of artifacts",
			artifacts: []*models.ActionArtifact{
				{ID: 1, Name: "build", SizeInBytes: 1024, RunID: 9},
				{ID: 2, Name: "test", SizeInBytes: 2048, RunID: 9, Expired: true},
			},
			format: FormatJSON,
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, `"id": 1`)
				assert.Contains(t, out, `"name": "build"`)
				assert.Contains(t, out, `"size_in_bytes": 1024`)
				assert.Contains(t, out, `"run_id": 9`)
			},
		},
		{
			name:      "empty list",
			artifacts: []*models.ActionArtifact{},
			format:    FormatJSON,
			check: func(t *testing.T, out string) {
				assert.JSONEq(t, "[]", out)
			},
		},
		{
			name:      "nil artifact in list",
			artifacts: []*models.ActionArtifact{{ID: 1}, nil, {ID: 2}},
			format:    FormatJSON,
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, `"id": 1`)
				assert.Contains(t, out, `"id": 2`)
			},
		},
		{
			name: "table format renders headers",
			artifacts: []*models.ActionArtifact{
				{ID: 1, Name: "build", SizeInBytes: 1024, RunID: 9},
			},
			format: FormatTable,
			check: func(t *testing.T, out string) {
				for _, h := range []string{"ID", "NAME", "SIZE", "EXPIRED", "RUN"} {
					assert.Contains(t, out, h)
				}
				assert.Contains(t, out, "build")
			},
		},
		{
			name: "plain format renders one line per artifact",
			artifacts: []*models.ActionArtifact{
				{ID: 1, Name: "build", SizeInBytes: 1024, RunID: 9},
				{ID: 2, Name: "test", SizeInBytes: 2048, RunID: 9, Expired: true},
			},
			format: FormatPlain,
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "1 build size=1024 run=9")
				assert.Contains(t, out, "2 test size=2048 (expired) run=9")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintActionArtifacts(tt.artifacts)

			w.Close()
			os.Stdout = old

			require.NoError(t, err)

			var buf bytes.Buffer
			buf.ReadFrom(r)
			out := buf.String()

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}

func TestFormatArtifactLine(t *testing.T) {
	tests := []struct {
		name   string
		item   shared.ActionArtifactListItem
		fields []string
		want   string
	}{
		{
			name: "default format",
			item: shared.ActionArtifactListItem{ID: 1, Name: "build", SizeInBytes: 1024, RunID: 9},
			want: "1 build size=1024 run=9",
		},
		{
			name: "expired artifact",
			item: shared.ActionArtifactListItem{ID: 2, Name: "old", SizeInBytes: 8, Expired: true},
			want: "2 old size=8 (expired)",
		},
		{
			name:   "with fields - id and size_in_bytes",
			item:   shared.ActionArtifactListItem{ID: 42, Name: "build", SizeInBytes: 1024},
			fields: []string{"id", "size_in_bytes"},
			want:   "42 1024",
		},
		{
			name:   "with fields - zero-valued numeric fields still render",
			item:   shared.ActionArtifactListItem{ID: 1, Name: "empty", SizeInBytes: 0, RunID: 0},
			fields: []string{"id", "size_in_bytes", "run_id"},
			want:   "1 0 0",
		},
		{
			name:   "with fields - name and archive_download_url",
			item:   shared.ActionArtifactListItem{ID: 1, Name: "build", ArchiveDownloadURL: "https://ex/a.zip"},
			fields: []string{"name", "archive_download_url"},
			want:   "build https://ex/a.zip",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &outputImpl{}
			got := p.formatArtifactLine(tt.item, tt.fields)
			assert.Equal(t, tt.want, got)
		})
	}
}
