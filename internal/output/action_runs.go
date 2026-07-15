package output

import (
	"fmt"
	"os"
	"strconv"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/olekukonko/tablewriter"
)

// PrintActionRuns prints a list of workflow runs (format-aware).
// Default table columns follow the #44 decision: #, status, workflow, event,
// ref, duration, trigger.
func (p *outputImpl) PrintActionRuns(runs []*models.ActionRun) error {
	items := shared.MapActionRunsToListItems(runs)
	switch p.format {
	case FormatTable:
		return p.printActionRunsTable(items)
	case FormatPlain:
		return p.printActionRunsPlain(items)
	default:
		return p.printJSON(items)
	}
}

func (p *outputImpl) printActionRunsTable(items []shared.ActionRunListItem) error {
	if len(items) == 0 {
		return nil
	}
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("#", "STATUS", "WORKFLOW", "EVENT", "REF", "DURATION", "TRIGGER")
	for _, r := range items {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append(
			strconv.FormatInt(r.Num, 10),
			r.Status,
			r.Workflow,
			r.Event,
			r.Ref,
			r.Duration,
			r.Trigger,
		)
	}
	return table.Render()
}

func (p *outputImpl) printActionRunsPlain(items []shared.ActionRunListItem) error {
	for _, r := range items {
		//nolint:forbidigo // plain text output requires fmt.Println
		fmt.Println(p.formatActionRunLine(r, p.fields))
	}
	return nil
}

// formatActionRunLine formats a single run line; honors --fields when set.
func (p *outputImpl) formatActionRunLine(r shared.ActionRunListItem, fields []string) string {
	if len(fields) == 0 {
		line := strconv.FormatInt(r.Num, 10) + " " + r.Status + " " + r.Workflow
		if r.Event != "" {
			line += " (" + r.Event + ")"
		}
		if r.Ref != "" {
			line += " " + r.Ref
		}
		if r.Duration != "" {
			line += " " + r.Duration
		}
		if r.Trigger != "" {
			line += " @" + r.Trigger
		}
		return line
	}
	var parts []string
	for _, f := range fields {
		switch f {
		case "num": //nolint:goconst // --fields selector shared across output mappers
			parts = append(parts, strconv.FormatInt(r.Num, 10))
		case "title": //nolint:goconst // --fields selector shared across output mappers
			parts = append(parts, r.Title)
		case "status":
			parts = append(parts, r.Status)
		case "workflow":
			parts = append(parts, r.Workflow)
		case "event":
			parts = append(parts, r.Event)
		case "ref":
			parts = append(parts, r.Ref)
		case "duration":
			if r.Duration != "" {
				parts = append(parts, r.Duration)
			}
		case "trigger":
			if r.Trigger != "" {
				parts = append(parts, "@"+r.Trigger)
			}
		case "when":
			if r.When != "" {
				parts = append(parts, r.When)
			}
		case "commit":
			if r.Commit != "" {
				parts = append(parts, r.Commit)
			}
		case "url":
			if r.URL != "" {
				parts = append(parts, r.URL)
			}
		}
	}
	return joinParts(parts)
}

// PrintActionRunView prints a single workflow run detail (format-aware).
func (p *outputImpl) PrintActionRunView(run shared.ActionRunViewResponse) error {
	switch p.format {
	case FormatTable:
		return p.printActionRunViewTable(run)
	case FormatPlain:
		return p.printActionRunViewPlain(run)
	default:
		return p.printJSON(run)
	}
}

func (p *outputImpl) printActionRunViewTable(run shared.ActionRunViewResponse) error {
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("Field", "Value")
	appendRow := func(k, v string) {
		if v == "" {
			return
		}
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append(k, v)
	}
	appendRow("#", strconv.FormatInt(run.Num, 10))
	appendRow("Title", run.Title)
	appendRow("Status", run.Status)
	appendRow("Workflow", run.Workflow)
	appendRow("Event", run.Event)
	appendRow("Ref", run.Ref)
	appendRow("Commit", run.Commit)
	appendRow("Trigger", run.Trigger)
	appendRow("Duration", run.Duration)
	appendRow("Started", run.Started)
	appendRow("Stopped", run.Stopped)
	appendRow("URL", run.URL)
	return table.Render()
}

func (p *outputImpl) printActionRunViewPlain(run shared.ActionRunViewResponse) error {
	//nolint:forbidigo // plain text output requires fmt.Printf
	fmt.Printf("#%d %s [%s]\n", run.Num, run.Title, run.Status)
	for _, ln := range []struct{ k, v string }{
		{"Workflow", run.Workflow},
		{"Event", run.Event},
		{"Ref", run.Ref},
		{"Commit", run.Commit},
		{"Trigger", run.Trigger},
		{"Duration", run.Duration},
		{"Started", run.Started},
		{"URL", run.URL},
	} {
		if ln.v != "" {
			//nolint:forbidigo // plain text output requires fmt.Printf
			fmt.Printf("%s: %s\n", ln.k, ln.v)
		}
	}
	return nil
}
