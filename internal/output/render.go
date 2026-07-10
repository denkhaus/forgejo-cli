package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/olekukonko/tablewriter"
)

// ANSI color escape sequences used for the optional colorized state column.
const (
	ansiGreen = "\033[32m"
	ansiRed   = "\033[31m"
	ansiReset = "\033[0m"
)

// renderItems renders a slice of compact list items in the current format.
// items is used for json/yaml/minimal; cells (keyed by JSON field name) drive
// the table/csv/markdown/plain rendering. When fields are set, they select the
// columns (tabular) and projected keys (json/yaml).
func (p *outputImpl) renderItems(items any, defaultCols []string, cells []map[string]string) error {
	cols := defaultCols
	if len(p.fields) > 0 {
		cols = p.fields
	}

	rows := make([][]string, 0, len(cells))
	for _, c := range cells {
		row := make([]string, 0, len(cols))
		for _, col := range cols {
			row = append(row, c[col])
		}
		rows = append(rows, row)
	}

	// Colorize state columns in the human-readable table/plain formats only.
	if p.format == FormatTable || p.format == FormatPlain {
		rows = colorizeStateRows(rows, p.colorEnabled())
	}

	switch p.format {
	case FormatYAML:
		return p.printYAML(projectFields(items, p.fields))
	case FormatMinimal:
		return p.printJSONCompact(projectFields(items, p.fields))
	case FormatCSV:
		return p.printCSV(cols, rows)
	case FormatMarkdown:
		return p.printMarkdown(cols, rows)
	case FormatPlain:
		return p.renderPlainLines(joinRows(rows))
	default:
		if p.format == FormatJSON {
			return p.printJSON(projectFields(items, p.fields))
		}
		return p.renderTableFromRows(cols, rows)
	}
}

// renderTableFromRows renders headers + rows via tablewriter.
func (p *outputImpl) renderTableFromRows(headers []string, rows [][]string) error {
	if len(rows) == 0 {
		return nil
	}
	table := tablewriter.NewWriter(os.Stdout)
	table.Header(shared.ToAny(headers)...)
	for _, r := range rows {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append(shared.ToAny(r)...)
	}
	return table.Render()
}

// renderPlainLines prints one line per entry.
func (p *outputImpl) renderPlainLines(lines []string) error {
	for _, l := range lines {
		//nolint:forbidigo // plain text output requires fmt.Println
		fmt.Println(l)
	}
	return nil
}

// joinRows joins each row's cells with spaces for plain output.
func joinRows(rows [][]string) []string {
	lines := make([]string, 0, len(rows))
	for _, r := range rows {
		nonEmpty := make([]string, 0, len(r))
		for _, cell := range r {
			if cell != "" {
				nonEmpty = append(nonEmpty, cell)
			}
		}
		lines = append(lines, strings.Join(nonEmpty, " "))
	}
	return lines
}

// colorizeStateRows wraps open/closed cells with ANSI color when enabled.
func colorizeStateRows(rows [][]string, enabled bool) [][]string {
	if !enabled {
		return rows
	}
	for _, row := range rows {
		for i, cell := range row {
			row[i] = colorizeState(cell)
		}
	}
	return rows
}

// colorizeState wraps known state tokens with ANSI color.
func colorizeState(s string) string {
	switch s {
	case constants.StateOpen:
		return ansiGreen + s + ansiReset
	case constants.StateClosed:
		return ansiRed + s + ansiReset
	default:
		return s
	}
}

// projectFields returns items projected to only the requested JSON field keys.
// When no fields are requested, items is returned unchanged.
func projectFields(items any, fields []string) any {
	if len(fields) == 0 {
		return items
	}
	b, err := json.Marshal(items)
	if err != nil {
		return items
	}
	var arr []map[string]any
	if err := json.Unmarshal(b, &arr); err != nil {
		return items
	}
	out := make([]map[string]any, 0, len(arr))
	for _, m := range arr {
		row := make(map[string]any, len(fields))
		for _, f := range fields {
			if v, ok := m[f]; ok {
				row[f] = v
			}
		}
		out = append(out, row)
	}
	return out
}
