package output

import (
	"fmt"
	"os"
	"strconv"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/olekukonko/tablewriter"
)

// PrintActionArtifacts prints a list of action artifacts (format-aware).
// Default table columns: id, name, size, expired, run.
func (p *outputImpl) PrintActionArtifacts(artifacts []*models.ActionArtifact) error {
	items := shared.MapActionArtifactsToListItems(artifacts)
	switch p.format {
	case FormatTable:
		return p.printActionArtifactsTable(items)
	case FormatPlain:
		return p.printActionArtifactsPlain(items)
	default:
		return p.printJSON(items)
	}
}

func (p *outputImpl) printActionArtifactsTable(items []shared.ActionArtifactListItem) error {
	if len(items) == 0 {
		return nil
	}
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("ID", "NAME", "SIZE", "EXPIRED", "RUN")
	for _, a := range items {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append(
			strconv.FormatInt(a.ID, 10),
			a.Name,
			strconv.FormatInt(a.SizeInBytes, 10),
			strconv.FormatBool(a.Expired),
			strconv.FormatInt(a.RunID, 10),
		)
	}
	return table.Render()
}

func (p *outputImpl) printActionArtifactsPlain(items []shared.ActionArtifactListItem) error {
	for _, a := range items {
		//nolint:forbidigo // plain text output requires fmt.Println
		fmt.Println(p.formatArtifactLine(a, p.fields))
	}
	return nil
}

// formatArtifactLine formats a single artifact line; honors --fields when set.
func (p *outputImpl) formatArtifactLine(a shared.ActionArtifactListItem, fields []string) string {
	if len(fields) == 0 {
		line := strconv.FormatInt(a.ID, 10) + " " + a.Name
		if a.SizeInBytes != 0 {
			line += " size=" + strconv.FormatInt(a.SizeInBytes, 10)
		}
		if a.Expired {
			line += " (expired)"
		}
		if a.RunID != 0 {
			line += " run=" + strconv.FormatInt(a.RunID, 10)
		}
		return line
	}
	var parts []string
	for _, f := range fields {
		switch f {
		case FieldID:
			parts = append(parts, strconv.FormatInt(a.ID, 10))
		case FieldName:
			parts = append(parts, a.Name)
		case FieldSize:
			// Explicitly selected → render even when 0 (the --fields contract).
			parts = append(parts, strconv.FormatInt(a.SizeInBytes, 10))
		case FieldExpired:
			parts = append(parts, strconv.FormatBool(a.Expired))
		case FieldRunID:
			// Explicitly selected → render even when 0 (the --fields contract).
			parts = append(parts, strconv.FormatInt(a.RunID, 10))
		case FieldCreatedAt:
			if a.CreatedAt != "" {
				parts = append(parts, a.CreatedAt)
			}
		case FieldUpdated, FieldUpdatedAt:
			if a.UpdatedAt != "" {
				parts = append(parts, a.UpdatedAt)
			}
		case FieldExpiresAt:
			if a.ExpiresAt != "" {
				parts = append(parts, a.ExpiresAt)
			}
		case FieldDownloadURL:
			if a.ArchiveDownloadURL != "" {
				parts = append(parts, a.ArchiveDownloadURL)
			}
		}
	}
	return joinParts(parts)
}
