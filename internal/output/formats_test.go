package output

import (
	"bytes"
	"os"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintYAML(t *testing.T) {
	tests := []struct {
		name    string
		data    any
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name: "simple struct",
			data: struct{ Name string }{Name: "test"},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "name: test")
			},
		},
		{
			name: "slice of items",
			data: []shared.IssueListItem{
				{Num: 1, Title: "Bug", State: "open"},
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "- num: 1")
				assert.Contains(t, out, "title: Bug")
			},
		},
		{
			name:    "nil data",
			data:    nil,
			wantErr: false, // yaml.Marshal handles nil
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Capture stdout
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.printYAML(tt.data)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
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

func TestPrintJSONCompact(t *testing.T) {
	tests := []struct {
		name  string
		data  any
		check func(t *testing.T, out string)
	}{
		{
			name: "simple object",
			data: map[string]any{"num": 1, "title": "test"},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, `"num":1`)
				assert.Contains(t, out, `"title":"test"`)
			},
		},
		{
			name: "nested struct",
			data: struct {
				Num    int64
				Title  string
				Labels []string
			}{Num: 1, Title: "Bug", Labels: []string{"urgent"}},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, `"Num":1`)
				assert.Contains(t, out, `"Title":"Bug"`)
				assert.Contains(t, out, `"urgent"`)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.printJSONCompact(tt.data)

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

func TestPrintCSV(t *testing.T) {
	tests := []struct {
		name    string
		headers []string
		rows    [][]string
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name:    "simple table",
			headers: []string{"ID", "Name", "State"},
			rows: [][]string{
				{"1", "Bug", "open"},
				{"2", "Feature", "closed"},
			},
			check: func(t *testing.T, out string) {
				lines := splitLines(out)
				assert.Contains(t, lines[0], "ID,Name,State")
				assert.Contains(t, lines[1], "1,Bug,open")
				assert.Contains(t, lines[2], "2,Feature,closed")
			},
		},
		{
			name:    "special characters in values",
			headers: []string{"Title"},
			rows: [][]string{
				{"Bug: \"critical\" issue"},
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "Bug:")
				assert.Contains(t, out, "critical")
			},
		},
		{
			name:    "empty rows",
			headers: []string{"ID", "Name"},
			rows:    [][]string{},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "ID,Name")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.printCSV(tt.headers, tt.rows)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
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

func TestPrintMarkdown(t *testing.T) {
	tests := []struct {
		name    string
		headers []string
		rows    [][]string
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name:    "simple table",
			headers: []string{"ID", "Name", "State"},
			rows: [][]string{
				{"1", "Bug", "open"},
				{"2", "Feature", "closed"},
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "| ID | Name | State |")
				assert.Contains(t, out, "| --- | --- | --- |")
				assert.Contains(t, out, "| 1 | Bug | open |")
				assert.Contains(t, out, "| 2 | Feature | closed |")
			},
		},
		{
			name:    "single column",
			headers: []string{"Title"},
			rows: [][]string{
				{"Issue 1"},
				{"Issue 2"},
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "| Title |")
				assert.Contains(t, out, "| --- |")
				assert.Contains(t, out, "| Issue 1 |")
			},
		},
		{
			name:    "empty rows",
			headers: []string{"ID", "Name"},
			rows:    [][]string{},
			check: func(t *testing.T, out string) {
				// Should still have header and separator
				assert.Contains(t, out, "| ID | Name |")
				assert.Contains(t, out, "| --- | --- |")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.printMarkdown(tt.headers, tt.rows)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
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

func splitLines(s string) []string {
	lines := make([]string, 0)
	for _, line := range splitLinesHelper(s) {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func splitLinesHelper(s string) []string {
	lines := make([]string, 0)
	start := 0
	for i, c := range s {
		if c == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}
