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

func TestPrintActionRunJobs(t *testing.T) {
	tests := []struct {
		name   string
		jobs   []*models.ActionRunJob
		format Format
		check  func(t *testing.T, out string)
	}{
		{
			name: "list of jobs",
			jobs: []*models.ActionRunJob{
				{ID: 1, Name: "build", Status: "success", Attempt: 1, RunsOn: []string{"ubuntu-latest"}, RunID: 99},
				{ID: 2, Name: "test", Status: "failure", Attempt: 2, RunsOn: []string{"ubuntu-latest"}, RunID: 99},
			},
			format: FormatJSON,
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, `"id": 1`)
				assert.Contains(t, out, `"name": "build"`)
				assert.Contains(t, out, `"status": "success"`)
				assert.Contains(t, out, `"runs_on": "ubuntu-latest"`)
				assert.Contains(t, out, `"attempt": 1`)
			},
		},
		{
			name:   "empty list",
			jobs:   []*models.ActionRunJob{},
			format: FormatJSON,
			check: func(t *testing.T, out string) {
				assert.JSONEq(t, "[]", out)
			},
		},
		{
			name:   "nil job in list",
			jobs:   []*models.ActionRunJob{{ID: 1}, nil, {ID: 2}},
			format: FormatJSON,
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, `"id": 1`)
				assert.Contains(t, out, `"id": 2`)
			},
		},
		{
			name: "table format renders headers",
			jobs: []*models.ActionRunJob{
				{ID: 1, Name: "build", Status: "success", Attempt: 1, RunsOn: []string{"ubuntu-latest"}},
				{ID: 2, Name: "test", Status: "failure", Attempt: 2, RunsOn: []string{"ubuntu-latest"}},
			},
			format: FormatTable,
			check: func(t *testing.T, out string) {
				// tablewriter renders the RUNS_ON header as "RUNS ON" (_ -> space).
				for _, h := range []string{"ID", "STATUS", "NAME", "ATTEMPT", "RUNS ON"} {
					assert.Contains(t, out, h)
				}
				assert.Contains(t, out, "build")
			},
		},
		{
			name: "plain format renders one line per job",
			jobs: []*models.ActionRunJob{
				{ID: 1, Name: "build", Status: "success", Attempt: 1, RunsOn: []string{"ubuntu-latest"}},
				{ID: 2, Name: "test", Status: "failure", Attempt: 2, RunsOn: []string{"ubuntu-latest"}},
			},
			format: FormatPlain,
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "1 success build attempt=1 [ubuntu-latest]")
				assert.Contains(t, out, "2 failure test attempt=2 [ubuntu-latest]")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintActionRunJobs(tt.jobs)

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

func TestFormatActionRunJobLine(t *testing.T) {
	tests := []struct {
		name   string
		job    shared.ActionRunJobListItem
		fields []string
		want   string
	}{
		{
			name: "default format",
			job: shared.ActionRunJobListItem{
				ID: 1, Status: "success", Name: "build", Attempt: 1, RunsOn: "ubuntu-latest",
			},
			fields: nil,
			want:   "1 success build attempt=1 [ubuntu-latest]",
		},
		{
			name: "minimal job",
			job:  shared.ActionRunJobListItem{ID: 2, Status: "running", Name: "test"},
			want: "2 running test",
		},
		{
			name:   "with fields - id and attempt",
			job:    shared.ActionRunJobListItem{ID: 456, Attempt: 3, Name: "build"},
			fields: []string{"id", "attempt"},
			want:   "456 3",
		},
		{
			name:   "with fields - runs_on and run_id",
			job:    shared.ActionRunJobListItem{ID: 789, RunsOn: "ubuntu-latest", RunID: 42},
			fields: []string{"id", "runs_on", "run_id"},
			want:   "789 ubuntu-latest 42",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &outputImpl{}
			got := p.formatActionRunJobLine(tt.job, tt.fields)
			assert.Equal(t, tt.want, got)
		})
	}
}
