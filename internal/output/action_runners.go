package output

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/olekukonko/tablewriter"
)

// PrintActionRunners prints a list of action runners (format-aware).
// Default table columns follow the #46 decision: id, name, status, labels, version.
func (p *outputImpl) PrintActionRunners(runners []*models.ActionRunner) error {
	items := shared.MapActionRunnersToListItems(runners)
	switch p.format {
	case FormatTable:
		return p.printActionRunnersTable(items)
	case FormatPlain:
		return p.printActionRunnersPlain(items)
	default:
		return p.printJSON(items)
	}
}

func (p *outputImpl) printActionRunnersTable(items []shared.ActionRunnerListItem) error {
	if len(items) == 0 {
		return nil
	}
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("ID", "NAME", "STATUS", "LABELS", "VERSION")
	for _, r := range items {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append(
			strconv.FormatInt(r.ID, 10),
			r.Name,
			r.Status,
			strings.Join(r.Labels, ","),
			r.Version,
		)
	}
	return table.Render()
}

func (p *outputImpl) printActionRunnersPlain(items []shared.ActionRunnerListItem) error {
	for _, r := range items {
		//nolint:forbidigo // plain text output requires fmt.Println
		fmt.Println(p.formatActionRunnerLine(r, p.fields))
	}
	return nil
}

// formatActionRunnerLine formats a single runner line; honors --fields when set.
func (p *outputImpl) formatActionRunnerLine(r shared.ActionRunnerListItem, fields []string) string {
	if len(fields) == 0 {
		line := strconv.FormatInt(r.ID, 10) + " " + r.Name + " " + r.Status
		if l := strings.Join(r.Labels, ","); l != "" {
			line += " [" + l + "]"
		}
		if r.Version != "" {
			line += " " + r.Version
		}
		return line
	}
	var parts []string
	for _, f := range fields {
		switch f {
		case "id":
			parts = append(parts, strconv.FormatInt(r.ID, 10))
		case "name":
			parts = append(parts, r.Name)
		case "status":
			parts = append(parts, r.Status)
		case "labels": //nolint:goconst // --fields selector shared across output mappers
			if l := strings.Join(r.Labels, ","); l != "" {
				parts = append(parts, l)
			}
		case "version":
			if r.Version != "" {
				parts = append(parts, r.Version)
			}
		}
	}
	return joinParts(parts)
}

// PrintActionRunnerView prints a single runner detail (format-aware).
func (p *outputImpl) PrintActionRunnerView(runner shared.ActionRunnerViewResponse) error {
	switch p.format {
	case FormatTable:
		return p.printActionRunnerViewTable(runner)
	case FormatPlain:
		return p.printActionRunnerViewPlain(runner)
	default:
		return p.printJSON(runner)
	}
}

func (p *outputImpl) printActionRunnerViewTable(runner shared.ActionRunnerViewResponse) error {
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("Field", "Value")
	appendRow := func(k, v string) {
		if v == "" {
			return
		}
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append(k, v)
	}
	appendRow("ID", strconv.FormatInt(runner.ID, 10))
	appendRow("Name", runner.Name)
	appendRow("Status", runner.Status)
	appendRow("Labels", strings.Join(runner.Labels, ","))
	appendRow("Version", runner.Version)
	appendRow("Description", runner.Description)
	appendRow("UUID", runner.UUID)
	if runner.Ephemeral {
		appendRow("Ephemeral", "true")
	}
	return table.Render()
}

func (p *outputImpl) printActionRunnerViewPlain(runner shared.ActionRunnerViewResponse) error {
	//nolint:forbidigo // plain text output requires fmt.Printf
	fmt.Printf("#%d %s [%s]\n", runner.ID, runner.Name, runner.Status)
	for _, ln := range []struct{ k, v string }{
		{"Labels", strings.Join(runner.Labels, ",")},
		{"Version", runner.Version},
		{"Description", runner.Description},
		{"UUID", runner.UUID},
	} {
		if ln.v != "" {
			//nolint:forbidigo // plain text output requires fmt.Printf
			fmt.Printf("%s: %s\n", ln.k, ln.v)
		}
	}
	if runner.Ephemeral {
		//nolint:forbidigo // plain text output requires fmt.Printf
		fmt.Printf("Ephemeral: true\n")
	}
	return nil
}

// PrintRegistrationToken prints a runner registration token (format-aware).
// The token is a credential; retrieval is the explicit purpose of this command,
// so it is never masked. Plain output emits the raw token for piping to act-runner.
func (p *outputImpl) PrintRegistrationToken(token *models.RegistrationToken) error {
	switch p.format {
	case FormatPlain:
		if token == nil {
			return nil
		}
		//nolint:forbidigo // plain text output requires fmt.Println
		fmt.Println(token.Token)
		return nil
	default:
		return p.printJSON(token)
	}
}
