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

func TestPrintActionTasks(t *testing.T) {
	tests := []struct {
		name   string
		tasks  []*models.ActionTask
		format Format
		check  func(t *testing.T, out string)
	}{
		{
			name: "list of tasks",
			tasks: []*models.ActionTask{
				{ID: 1, Name: "build", Status: "success", WorkflowID: "ci.yml", RunNumber: 10},
				{ID: 2, Name: "test", Status: "failure", WorkflowID: "ci.yml", RunNumber: 10},
			},
			format: FormatJSON,
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, `"id": 1`)
				assert.Contains(t, out, `"name": "build"`)
				assert.Contains(t, out, `"status": "success"`)
			},
		},
		{
			name:   "empty list",
			tasks:  []*models.ActionTask{},
			format: FormatJSON,
			check: func(t *testing.T, out string) {
				assert.JSONEq(t, "[]", out)
			},
		},
		{
			name:   "nil task in list",
			tasks:  []*models.ActionTask{{ID: 1}, nil, {ID: 2}},
			format: FormatJSON,
			check: func(t *testing.T, out string) {
				// nil entries are skipped by the mapper; both real ids remain.
				assert.Contains(t, out, `"id": 1`)
				assert.Contains(t, out, `"id": 2`)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintActionTasks(tt.tasks)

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

func TestFormatActionTaskLine(t *testing.T) {
	tests := []struct {
		name   string
		task   shared.ActionTaskListItem
		fields []string
		want   string
	}{
		{
			name: "default format",
			task: shared.ActionTaskListItem{
				ID:       1,
				Status:   "success",
				Name:     "build",
				Workflow: "ci.yml",
				Run:      10,
				Event:    "push",
				Ref:      "main",
			},
			fields: nil,
			want:   "1 success build ci.yml #10 (push) main",
		},
		{
			name: "minimal task",
			task: shared.ActionTaskListItem{
				ID:     2,
				Status: "running",
				Name:   "test",
			},
			fields: nil,
			want:   "2 running test",
		},
		{
			name: "with fields - id and status only",
			task: shared.ActionTaskListItem{
				ID:     456,
				Status: "failure",
				Name:   "build",
			},
			fields: []string{"id", "status"},
			want:   "456 failure",
		},
		{
			name: "with fields - workflow and run",
			task: shared.ActionTaskListItem{
				ID:       789,
				Workflow: "deploy.yml",
				Run:      3,
			},
			fields: []string{"id", "workflow", "run"},
			want:   "789 deploy.yml 3",
		},
		{
			name: "with fields - run when zero",
			task: shared.ActionTaskListItem{
				ID:     100,
				Status: "blocked",
				Name:   "lint",
				Run:    0,
			},
			fields: []string{"id", "run"},
			want:   "100",
		},
		{
			name: "with fields - commit and url",
			task: shared.ActionTaskListItem{
				ID:     200,
				Status: "success",
				Commit: "abc123",
				URL:    "https://example.com/tasks/200",
			},
			fields: []string{"id", "commit", "url"},
			want:   "200 abc123 https://example.com/tasks/200",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &outputImpl{}
			got := p.formatActionTaskLine(tt.task, tt.fields)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPrintActionTasksTable(t *testing.T) {
	tests := []struct {
		name  string
		items []shared.ActionTaskListItem
		check func(t *testing.T, out string)
	}{
		{
			name: "multiple tasks",
			items: []shared.ActionTaskListItem{
				{ID: 1, Status: "success", Name: "build", Workflow: "ci.yml", Run: 10, Event: "push"},
				{ID: 2, Status: "failure", Name: "test", Workflow: "ci.yml", Run: 10, Event: "pull_request"},
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "STATUS")
				assert.Contains(t, out, "build")
				assert.Contains(t, out, "test")
			},
		},
		{
			name:  "empty list",
			items: []shared.ActionTaskListItem{},
			check: func(t *testing.T, out string) {
				assert.Empty(t, out)
			},
		},
		{
			name: "single task",
			items: []shared.ActionTaskListItem{
				{ID: 123, Status: "running", Name: "deploy", Workflow: "deploy.yml", Run: 5, Event: ""},
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "deploy")
				assert.Contains(t, out, "123")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.printActionTasksTable(tt.items)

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

func TestPrintActionTasksPlain(t *testing.T) {
	tests := []struct {
		name    string
		items   []shared.ActionTaskListItem
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name: "multiple tasks",
			items: []shared.ActionTaskListItem{
				{ID: 1, Status: "success", Name: "build", Workflow: "ci.yml", Run: 10, Event: "push", Ref: "main"},
				{ID: 2, Status: "failure", Name: "test", Workflow: "ci.yml", Run: 10, Event: "pull_request", Ref: "dev"},
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "1 success build ci.yml #10")
				assert.Contains(t, out, "2 failure test ci.yml #10")
			},
		},
		{
			name:  "empty list",
			items: []shared.ActionTaskListItem{},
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
			err := p.printActionTasksPlain(tt.items)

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
