package output

import (
	"fmt"
	"os"
	"strconv"

	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/olekukonko/tablewriter"
)

// PrintActionRunJobView prints a single workflow job detail incl. its step
// list (format-aware). Table output renders the job's key fields as a
// field/value table followed by the steps table.
func (p *outputImpl) PrintActionRunJobView(job shared.ActionRunJobViewResponse) error {
	switch p.format {
	case FormatTable:
		return p.printActionRunJobViewTable(job)
	case FormatPlain:
		return p.printActionRunJobViewPlain(job)
	default:
		return p.printJSON(job)
	}
}

func (p *outputImpl) printActionRunJobViewTable(job shared.ActionRunJobViewResponse) error {
	head := tablewriter.NewWriter(os.Stdout)
	head.Header("Field", "Value")
	appendRow := func(k, v string) {
		if v == "" {
			return
		}
		//nolint:errcheck // table append errors are non-critical for CLI output
		head.Append(k, v)
	}
	appendRow("Job", strconv.FormatInt(job.ID, 10))
	appendRow("Name", job.Name)
	appendRow("Status", job.Status)
	appendRow("Run", strconv.FormatInt(job.RunID, 10))
	appendRow("Attempt", strconv.FormatInt(job.Attempt, 10))
	appendRow("URL", job.URL)
	if err := head.Render(); err != nil {
		return err
	}

	if len(job.Steps) == 0 {
		return nil
	}
	steps := tablewriter.NewWriter(os.Stdout)
	steps.Header("#", "STEP", "STATUS", "STARTED", "STOPPED")
	for _, s := range job.Steps {
		//nolint:errcheck // table append errors are non-critical for CLI output
		steps.Append(
			strconv.FormatInt(s.Number, 10),
			s.Name,
			s.Status,
			s.Started,
			s.Stopped,
		)
	}
	return steps.Render()
}

func (p *outputImpl) printActionRunJobViewPlain(job shared.ActionRunJobViewResponse) error {
	//nolint:forbidigo // plain text output requires fmt.Printf
	fmt.Printf("#%d %s [%s]\n", job.ID, job.Name, job.Status)
	for _, ln := range []struct{ k, v string }{
		{"Run", strconv.FormatInt(job.RunID, 10)},
		{"Attempt", strconv.FormatInt(job.Attempt, 10)},
		{"URL", job.URL},
	} {
		if ln.v != "" {
			//nolint:forbidigo // plain text output requires fmt.Printf
			fmt.Printf("%s: %s\n", ln.k, ln.v)
		}
	}
	for _, s := range job.Steps {
		//nolint:forbidigo // plain text output requires fmt.Printf
		fmt.Printf("  %d %s [%s]\n", s.Number, s.Name, s.Status)
	}
	return nil
}
