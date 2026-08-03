package output

import (
	"fmt"
	"os"
	"strconv"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/olekukonko/tablewriter"
)

// PrintActionRunJobs prints a run's jobs (format-aware).
// Default table columns: id, status, name, attempt, runs_on.
func (p *outputImpl) PrintActionRunJobs(jobs []*models.ActionRunJob) error {
	items := shared.MapActionRunJobsToListItems(jobs)
	switch p.format {
	case FormatTable:
		return p.printActionRunJobsTable(items)
	case FormatPlain:
		return p.printActionRunJobsPlain(items)
	default:
		return p.printJSON(items)
	}
}

func (p *outputImpl) printActionRunJobsTable(items []shared.ActionRunJobListItem) error {
	if len(items) == 0 {
		return nil
	}
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("ID", "STATUS", "NAME", "ATTEMPT", "RUNS_ON")
	for _, j := range items {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append(
			strconv.FormatInt(j.ID, 10),
			j.Status,
			j.Name,
			strconv.FormatInt(j.Attempt, 10),
			j.RunsOn,
		)
	}
	return table.Render()
}

func (p *outputImpl) printActionRunJobsPlain(items []shared.ActionRunJobListItem) error {
	for _, j := range items {
		//nolint:forbidigo // plain text output requires fmt.Println
		fmt.Println(p.formatActionRunJobLine(j, p.fields))
	}
	return nil
}

// formatActionRunJobLine formats a single job line; honors --fields when set.
func (p *outputImpl) formatActionRunJobLine(j shared.ActionRunJobListItem, fields []string) string {
	if len(fields) == 0 {
		line := strconv.FormatInt(j.ID, 10) + " " + j.Status + " " + j.Name
		if j.Attempt != 0 {
			line += " attempt=" + strconv.FormatInt(j.Attempt, 10)
		}
		if j.RunsOn != "" {
			line += " [" + j.RunsOn + "]"
		}
		return line
	}
	var parts []string
	for _, f := range fields {
		switch f {
		case FieldID:
			parts = append(parts, strconv.FormatInt(j.ID, 10))
		case FieldName:
			parts = append(parts, j.Name)
		case FieldStatus:
			parts = append(parts, j.Status)
		case FieldAttempt:
			if j.Attempt != 0 {
				parts = append(parts, strconv.FormatInt(j.Attempt, 10))
			}
		case FieldRunsOn:
			parts = append(parts, j.RunsOn)
		case FieldRunID:
			if j.RunID != 0 {
				parts = append(parts, strconv.FormatInt(j.RunID, 10))
			}
		case FieldNeeds:
			if j.Needs != "" {
				parts = append(parts, j.Needs)
			}
		}
	}
	return joinParts(parts)
}
