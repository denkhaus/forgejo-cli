package output

import (
	"fmt"
	"os"
	"strconv"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/olekukonko/tablewriter"
)

// PrintActionTasks prints a list of action tasks (format-aware).
// Default table columns: id, status, name, workflow, run, event.
func (p *outputImpl) PrintActionTasks(tasks []*models.ActionTask) error {
	items := shared.MapActionTasksToListItems(tasks)
	switch p.format {
	case FormatTable:
		return p.printActionTasksTable(items)
	case FormatPlain:
		return p.printActionTasksPlain(items)
	default:
		return p.printJSON(items)
	}
}

func (p *outputImpl) printActionTasksTable(items []shared.ActionTaskListItem) error {
	if len(items) == 0 {
		return nil
	}
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("ID", "STATUS", "NAME", "WORKFLOW", "RUN", "EVENT")
	for _, t := range items {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append(
			strconv.FormatInt(t.ID, 10),
			t.Status,
			t.Name,
			t.Workflow,
			strconv.FormatInt(t.Run, 10),
			t.Event,
		)
	}
	return table.Render()
}

func (p *outputImpl) printActionTasksPlain(items []shared.ActionTaskListItem) error {
	for _, t := range items {
		//nolint:forbidigo // plain text output requires fmt.Println
		fmt.Println(p.formatActionTaskLine(t, p.fields))
	}
	return nil
}

// formatActionTaskLine formats a single task line; honors --fields when set.
func (p *outputImpl) formatActionTaskLine(t shared.ActionTaskListItem, fields []string) string {
	if len(fields) == 0 {
		line := strconv.FormatInt(t.ID, 10) + " " + t.Status + " " + t.Name
		if t.Workflow != "" {
			line += " " + t.Workflow
		}
		if t.Run != 0 {
			line += " #" + strconv.FormatInt(t.Run, 10)
		}
		if t.Event != "" {
			line += " (" + t.Event + ")"
		}
		if t.Ref != "" {
			line += " " + t.Ref
		}
		return line
	}
	var parts []string
	for _, f := range fields {
		switch f {
		case FieldID:
			parts = append(parts, strconv.FormatInt(t.ID, 10))
		case FieldName:
			parts = append(parts, t.Name)
		case FieldTitle:
			parts = append(parts, t.Title)
		case FieldStatus:
			parts = append(parts, t.Status)
		case FieldRun:
			if t.Run != 0 {
				parts = append(parts, strconv.FormatInt(t.Run, 10))
			}
		case FieldWorkflow:
			parts = append(parts, t.Workflow)
		case FieldEvent:
			parts = append(parts, t.Event)
		case FieldRef:
			parts = append(parts, t.Ref)
		case FieldCommit:
			if t.Commit != "" {
				parts = append(parts, t.Commit)
			}
		case FieldStarted:
			if t.Started != "" {
				parts = append(parts, t.Started)
			}
		case FieldCreated:
			if t.Created != "" {
				parts = append(parts, t.Created)
			}
		case FieldUpdated:
			if t.Updated != "" {
				parts = append(parts, t.Updated)
			}
		case FieldURL:
			if t.URL != "" {
				parts = append(parts, t.URL)
			}
		}
	}
	return joinParts(parts)
}
