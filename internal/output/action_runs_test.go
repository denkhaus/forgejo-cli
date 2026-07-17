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

func TestPrintActionRuns(t *testing.T) {
	tests := []struct {
		name    string
		runs    []*models.ActionRun
		format  Format
		wantErr bool
	}{
		{
			name: "list of runs",
			runs: []*models.ActionRun{
				{Index: 1, Title: "CI", Status: "success", WorkflowID: "ci.yml", PrettyRef: "main"},
				{Index: 2, Title: "Test", Status: "failure", WorkflowID: "test.yml", PrettyRef: "dev"},
			},
			format: FormatJSON,
		},
		{
			name:   "empty list",
			runs:   []*models.ActionRun{},
			format: FormatJSON,
		},
		{
			name:   "nil run in list",
			runs:   []*models.ActionRun{{Index: 1}, nil, {Index: 2}},
			format: FormatJSON,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintActionRuns(tt.runs)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			_ = r
		})
	}
}

func TestPrintActionRunView(t *testing.T) {
	tests := []struct {
		name    string
		run     shared.ActionRunViewResponse
		format  Format
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name: "full run view",
			run: shared.ActionRunViewResponse{
				Num:      123,
				Title:    "CI Pipeline",
				Status:   "success",
				Workflow: "ci.yml",
				Ref:      "main",
				Commit:   "abc123",
				Trigger:  "testuser",
				Duration: "1m30s",
			},
			format: FormatJSON,
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, `"num": 123`)
				assert.Contains(t, out, `"title": "CI Pipeline"`)
			},
		},
		{
			name: "minimal run view",
			run: shared.ActionRunViewResponse{
				Num:    456,
				Title:  "Test",
				Status: "failure",
			},
			format: FormatJSON,
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, `"num": 456`)
				assert.Contains(t, out, `"status": "failure"`)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintActionRunView(tt.run)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			var buf bytes.Buffer
			buf.ReadFrom(r)
			out := buf.String()

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}

func TestFormatActionRunLine(t *testing.T) {
	tests := []struct {
		name   string
		run    shared.ActionRunListItem
		fields []string
		want   string
	}{
		{
			name: "default format",
			run: shared.ActionRunListItem{
				Num:      123,
				Status:   "success",
				Workflow: "ci.yml",
				Event:    "push",
				Ref:      "main",
				Duration: "1m30s",
				Trigger:  "testuser",
			},
			fields: nil,
			want:   "123 success ci.yml (push) main 1m30s @testuser",
		},
		{
			name: "minimal run",
			run: shared.ActionRunListItem{
				Num:      1,
				Status:   "pending",
				Workflow: "test.yml",
			},
			fields: nil,
			want:   "1 pending test.yml",
		},
		{
			name: "with fields - num and status only",
			run: shared.ActionRunListItem{
				Num:      456,
				Status:   "failure",
				Workflow: "build.yml",
				Ref:      "dev",
			},
			fields: []string{"num", "status"},
			want:   "456 failure",
		},
		{
			name: "with fields - workflow and ref",
			run: shared.ActionRunListItem{
				Num:      789,
				Status:   "success",
				Workflow: "deploy.yml",
				Ref:      "prod",
			},
			fields: []string{"workflow", "ref"},
			want:   "deploy.yml prod",
		},
		{
			name: "with fields - duration when empty",
			run: shared.ActionRunListItem{
				Num:      100,
				Status:   "running",
				Workflow: "lint.yml",
				Duration: "",
			},
			fields: []string{"num", "duration"},
			want:   "100",
		},
		{
			name: "with fields - commit and url",
			run: shared.ActionRunListItem{
				Num:    200,
				Status: "success",
				Commit: "abc123",
				URL:    "https://example.com/runs/200",
			},
			fields: []string{"num", "commit", "url"},
			want:   "200 abc123 https://example.com/runs/200",
		},
		{
			name: "with fields - trigger with @ prefix",
			run: shared.ActionRunListItem{
				Num:     300,
				Status:  "success",
				Trigger: "john",
			},
			fields: []string{"num", "trigger"},
			want:   "300 @john",
		},
		{
			name: "with fields - when (started timestamp)",
			run: shared.ActionRunListItem{
				Num:  400,
				When: "2024-01-15 10:30:00",
			},
			fields: []string{"num", "when"},
			want:   "400 2024-01-15 10:30:00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &outputImpl{}
			got := p.formatActionRunLine(tt.run, tt.fields)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPrintActionRunsTable(t *testing.T) {
	tests := []struct {
		name    string
		items   []shared.ActionRunListItem
		wantErr bool
	}{
		{
			name: "multiple runs",
			items: []shared.ActionRunListItem{
				{Num: 1, Status: "success", Workflow: "ci.yml", Event: "push", Ref: "main", Duration: "1m", Trigger: "user1"},
				{Num: 2, Status: "failure", Workflow: "test.yml", Event: "pull_request", Ref: "dev", Duration: "30s", Trigger: "user2"},
			},
		},
		{
			name:  "empty list",
			items: []shared.ActionRunListItem{},
		},
		{
			name: "single run",
			items: []shared.ActionRunListItem{
				{Num: 123, Status: "pending", Workflow: "build.yml", Event: "push", Ref: "main", Duration: "", Trigger: ""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.printActionRunsTable(tt.items)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			_ = r
		})
	}
}

func TestPrintActionRunsPlain(t *testing.T) {
	tests := []struct {
		name    string
		items   []shared.ActionRunListItem
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name: "multiple runs",
			items: []shared.ActionRunListItem{
				{Num: 1, Status: "success", Workflow: "ci.yml", Event: "push", Ref: "main", Duration: "1m", Trigger: "user1"},
				{Num: 2, Status: "failure", Workflow: "test.yml", Event: "pull_request", Ref: "dev", Duration: "30s", Trigger: "user2"},
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "1 success ci.yml")
				assert.Contains(t, out, "2 failure test.yml")
			},
		},
		{
			name:  "empty list",
			items: []shared.ActionRunListItem{},
			check: func(t *testing.T, out string) {
				assert.Empty(t, out)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.printActionRunsPlain(tt.items)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			var buf bytes.Buffer
			buf.ReadFrom(r)
			out := buf.String()

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}

func TestPrintActionRunViewTable(t *testing.T) {
	tests := []struct {
		name    string
		run     shared.ActionRunViewResponse
		wantErr bool
	}{
		{
			name: "full run view",
			run: shared.ActionRunViewResponse{
				Num:      123,
				Title:    "CI Pipeline",
				Status:   "success",
				Workflow: "ci.yml",
				Event:    "push",
				Ref:      "main",
				Commit:   "abc123",
				Trigger:  "testuser",
				Duration: "1m30s",
				Started:  "2024-01-15 10:00:00",
				Stopped:  "2024-01-15 10:01:30",
				URL:      "https://example.com/runs/123",
			},
		},
		{
			name: "minimal run view",
			run: shared.ActionRunViewResponse{
				Num:    456,
				Title:  "Test",
				Status: "failure",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.printActionRunViewTable(tt.run)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			_ = r
		})
	}
}

func TestPrintActionRunViewPlain(t *testing.T) {
	tests := []struct {
		name    string
		run     shared.ActionRunViewResponse
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name: "full run view",
			run: shared.ActionRunViewResponse{
				Num:      123,
				Title:    "CI Pipeline",
				Status:   "success",
				Workflow: "ci.yml",
				Event:    "push",
				Ref:      "main",
				Commit:   "abc123",
				Trigger:  "testuser",
				Duration: "1m30s",
				Started:  "2024-01-15 10:00:00",
				URL:      "https://example.com/runs/123",
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "#123 CI Pipeline [success]")
				assert.Contains(t, out, "Workflow: ci.yml")
				assert.Contains(t, out, "Duration: 1m30s")
			},
		},
		{
			name: "minimal run view",
			run: shared.ActionRunViewResponse{
				Num:    456,
				Title:  "Test",
				Status: "failure",
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "#456 Test [failure]")
			},
		},
		{
			name: "run with empty fields",
			run: shared.ActionRunViewResponse{
				Num:    789,
				Title:  "Build",
				Status: "running",
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "#789 Build [running]")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.printActionRunViewPlain(tt.run)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			var buf bytes.Buffer
			buf.ReadFrom(r)
			out := buf.String()

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}
