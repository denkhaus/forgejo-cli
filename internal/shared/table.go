// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import (
	"io"
	"os"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
)

// NewTableWriter creates a new tablewriter with common settings for forgejo-cli.
// The table is configured for clean, minimal output suitable for CLI tools.
func NewTableWriter(w io.Writer) *tablewriter.Table {
	if w == nil {
		w = os.Stdout
	}

	twTable := tablewriter.NewWriter(w)

	// Configure with minimal borders and left alignment
	twTable.Options(
		tablewriter.WithHeaderAlignment(tw.AlignLeft),
		tablewriter.WithRowAlignment(tw.AlignLeft),
		//nolint:staticcheck // WithBorders is deprecated but WithRendition is more complex
		tablewriter.WithBorders(tw.Border{
			Left:   tw.Off,
			Right:  tw.Off,
			Top:    tw.Off,
			Bottom: tw.Off,
		}),
	)

	return twTable
}
