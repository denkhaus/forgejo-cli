package output

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJoinRows(t *testing.T) {
	tests := []struct {
		name string
		rows [][]string
		want []string
	}{
		{
			name: "basic rows",
			rows: [][]string{
				{"1", "Bug", "open"},
				{"2", "Feature", "closed"},
			},
			want: []string{
				"1 Bug open",
				"2 Feature closed",
			},
		},
		{
			name: "rows with empty cells",
			rows: [][]string{
				{"1", "", "open"},
				{"", "Feature", "closed"},
			},
			want: []string{
				"1 open",
				"Feature closed",
			},
		},
		{
			name: "empty rows",
			rows: [][]string{},
			want: []string{},
		},
		{
			name: "row with all empty cells",
			rows: [][]string{
				{"", "", ""},
			},
			want: []string{""},
		},
		{
			name: "mixed empty and non-empty",
			rows: [][]string{
				{"1", "", "bug", ""},
				{"", "2", "", "feature"},
			},
			want: []string{
				"1 bug",
				"2 feature",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := joinRows(tt.rows)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestColorizeStateRows(t *testing.T) {
	tests := []struct {
		name    string
		rows    [][]string
		enabled bool
		check   func(t *testing.T, rows [][]string)
	}{
		{
			name: "with color enabled",
			rows: [][]string{
				{"1", "open", "bug"},
				{"2", "closed", "feature"},
				{"3", "merged", "enhancement"},
			},
			enabled: true,
			check: func(t *testing.T, rows [][]string) {
				// open should be wrapped in green
				assert.Contains(t, rows[0][1], ansiGreen)
				assert.Contains(t, rows[0][1], constants.StateOpen)
				assert.Contains(t, rows[0][1], ansiReset)
				// closed should be wrapped in red
				assert.Contains(t, rows[1][1], ansiRed)
				assert.Contains(t, rows[1][1], constants.StateClosed)
				assert.Contains(t, rows[1][1], ansiReset)
				// other states unchanged
				assert.Equal(t, "merged", rows[2][1])
			},
		},
		{
			name: "with color disabled",
			rows: [][]string{
				{"1", "open", "bug"},
				{"2", "closed", "feature"},
			},
			enabled: false,
			check: func(t *testing.T, rows [][]string) {
				// rows should be unchanged
				assert.Equal(t, "open", rows[0][1])
				assert.Equal(t, "closed", rows[1][1])
			},
		},
		{
			name:    "empty rows",
			rows:    [][]string{},
			enabled: true,
			check: func(t *testing.T, rows [][]string) {
				assert.Empty(t, rows)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := colorizeStateRows(tt.rows, tt.enabled)
			tt.check(t, got)
		})
	}
}

func TestColorizeState(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{
			name: "open state",
			s:    constants.StateOpen,
			want: ansiGreen + constants.StateOpen + ansiReset,
		},
		{
			name: "closed state",
			s:    constants.StateClosed,
			want: ansiRed + constants.StateClosed + ansiReset,
		},
		{
			name: "other state",
			s:    "merged",
			want: "merged",
		},
		{
			name: "empty string",
			s:    "",
			want: "",
		},
		{
			name: "random text",
			s:    "some random state",
			want: "some random state",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := colorizeState(tt.s)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestProjectFields(t *testing.T) {
	tests := []struct {
		name   string
		items  any
		fields []string
		check  func(t *testing.T, result any)
	}{
		{
			name: "project single field",
			items: []map[string]any{
				{"num": float64(1), "title": "Bug", "state": "open"},
				{"num": float64(2), "title": "Feature", "state": "closed"},
			},
			fields: []string{"num", "state"},
			check: func(t *testing.T, result any) {
				arr, ok := result.([]map[string]any)
				require.True(t, ok)
				require.Len(t, arr, 2)
				assert.Len(t, arr[0], 2)
				assert.Equal(t, float64(1), arr[0]["num"])
				assert.Equal(t, "open", arr[0]["state"])
				assert.NotContains(t, arr[0], "title")
			},
		},
		{
			name: "no fields specified",
			items: []map[string]any{
				{"num": float64(1), "title": "Bug"},
			},
			fields: []string{},
			check: func(t *testing.T, result any) {
				// Should return original items unchanged
				arr, ok := result.([]map[string]any)
				require.True(t, ok)
				assert.Len(t, arr[0], 2)
			},
		},
		{
			name: "field that doesn't exist",
			items: []map[string]any{
				{"num": float64(1), "title": "Bug"},
			},
			fields: []string{"num", "nonexistent", "title"},
			check: func(t *testing.T, result any) {
				arr, ok := result.([]map[string]any)
				require.True(t, ok)
				assert.Len(t, arr[0], 2) // only num and title
				assert.NotContains(t, arr[0], "nonexistent")
			},
		},
		{
			name: "slice of structs",
			items: []struct {
				Num   int    `json:"num"`
				Title string `json:"title"`
			}{
				{Num: 1, Title: "Bug"},
			},
			fields: []string{"title"},
			check: func(t *testing.T, result any) {
				arr, ok := result.([]map[string]any)
				require.True(t, ok)
				assert.Len(t, arr, 1)
				assert.Len(t, arr[0], 1)
				assert.Equal(t, "Bug", arr[0]["title"])
			},
		},
		{
			name:   "nil items",
			items:  nil,
			fields: []string{"num"},
			check: func(t *testing.T, result any) {
				// Should return empty slice for nil input
				assert.NotNil(t, result)
				assert.Empty(t, result)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := projectFields(tt.items, tt.fields)
			tt.check(t, got)
		})
	}
}

func TestRenderPlainLines(t *testing.T) {
	tests := []struct {
		name    string
		lines   []string
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name:  "multiple lines",
			lines: []string{"line 1", "line 2", "line 3"},
			check: func(t *testing.T, out string) {
				lines := strings.Split(strings.TrimSpace(out), "\n")
				assert.Len(t, lines, 3)
				assert.Equal(t, "line 1", lines[0])
				assert.Equal(t, "line 2", lines[1])
				assert.Equal(t, "line 3", lines[2])
			},
		},
		{
			name:  "empty lines",
			lines: []string{},
			check: func(t *testing.T, out string) {
				assert.Empty(t, strings.TrimSpace(out))
			},
		},
		{
			name:  "single line",
			lines: []string{"only line"},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "only line")
			},
		},
		{
			name:  "lines with trailing newlines",
			lines: []string{"line 1\n", "line 2\n"},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "line 1")
				assert.Contains(t, out, "line 2")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.renderPlainLines(tt.lines)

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

func TestRenderTableFromRows(t *testing.T) {
	tests := []struct {
		name    string
		headers []string
		rows    [][]string
		wantErr bool
	}{
		{
			name:    "simple table",
			headers: []string{"ID", "Name", "State"},
			rows: [][]string{
				{"1", "Bug", "open"},
				{"2", "Feature", "closed"},
			},
		},
		{
			name:    "empty rows",
			headers: []string{"ID", "Name"},
			rows:    [][]string{},
		},
		{
			name:    "single row",
			headers: []string{"ID"},
			rows: [][]string{
				{"1"},
			},
		},
		{
			name:    "headers only",
			headers: []string{"Col1", "Col2"},
			rows:    [][]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			_, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.renderTableFromRows(tt.headers, tt.rows)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
