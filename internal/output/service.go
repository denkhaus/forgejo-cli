// Package output provides JSON output formatting for the CLI (LLM-optimized).
package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/denkhaus/forgejo-sdk/forgejo/v2/models"
	"github.com/olekukonko/tablewriter"
	"github.com/samber/do/v2"
)

// Format represents an output format.
type Format string

// Output format constants.
const (
	// FormatJSON outputs data in JSON format (default).
	FormatJSON Format = "json"
	// FormatTable outputs data in a human-readable table.
	FormatTable Format = "table"
	// FormatPlain outputs data as simple line-oriented text.
	FormatPlain Format = "plain"
	// FormatCSV outputs data as comma-separated values.
	FormatCSV Format = "csv"
	// FormatMarkdown outputs data as a Markdown table.
	FormatMarkdown Format = "markdown"
	// FormatYAML outputs data in YAML format.
	FormatYAML Format = "yaml"
	// FormatMinimal outputs data as compact JSON with minimal keys.
	FormatMinimal Format = "minimal"
)

// OutputService defines the interface for output formatting.
type OutputService interface {
	// Print outputs data as JSON
	Print(data any) error

	// PrintError outputs an error message to stderr as JSON
	PrintError(err error) error

	// PrintSuccess outputs a success message as JSON
	PrintSuccess(msg string) error

	// PrintIssues prints a list of issues with semi-compact keys for LLM efficiency.
	PrintIssues(issues []*models.Issue) error

	// PrintPullRequests prints a list of PRs with semi-compact keys for LLM efficiency.
	PrintPullRequests(prs []*models.PullRequest) error

	// PrintIssueView prints a single issue view with format support
	PrintIssueView(issue shared.IssueViewResponse) error

	// PrintPRView prints a single PR view with format support
	PrintPRView(pr shared.PRViewResponse) error

	// PrintActionRuns prints a list of workflow runs (format-aware).
	PrintActionRuns(runs []*models.ActionRun) error

	// PrintActionRunView prints a single workflow run detail (format-aware).
	PrintActionRunView(run shared.ActionRunViewResponse) error
	// PrintActionRunJobView prints a single workflow job detail incl. steps
	// (format-aware).
	PrintActionRunJobView(job shared.ActionRunJobViewResponse) error

	// PrintActionTasks prints a list of action tasks (format-aware).
	PrintActionTasks(tasks []*models.ActionTask) error

	// PrintActionRunJobs prints a run's jobs (format-aware).
	PrintActionRunJobs(jobs []*models.ActionRunJob) error

	// PrintActionArtifacts prints a list of action artifacts (format-aware).
	PrintActionArtifacts(artifacts []*models.ActionArtifact) error

	// PrintActionRunners prints a list of action runners (format-aware).
	PrintActionRunners(runners []*models.ActionRunner) error

	// PrintActionRunnerView prints a single runner detail (format-aware).
	PrintActionRunnerView(runner shared.ActionRunnerViewResponse) error

	// PrintRegistrationToken prints a runner registration token (format-aware).
	PrintRegistrationToken(token *models.RegistrationToken) error

	// SetFormat sets the output format
	SetFormat(f Format)

	// GetFormat returns the current output format
	GetFormat() Format

	// SetFields sets the fields to display
	SetFields(fields []string)

	// PrintIssuesWithFields prints issues with specific fields for plain output
	PrintIssuesWithFields(issues []shared.IssueListItem, fields []string) error

	// PrintRepos prints a list of repositories (format-aware).
	PrintRepos(repos []*models.Repository) error

	// PrintBranches prints a list of branches (format-aware).
	PrintBranches(branches []*models.Branch) error

	// PrintMilestones prints a list of milestones (format-aware).
	PrintMilestones(ms []*models.Milestone) error

	// PrintReleases prints a list of releases (format-aware).
	PrintReleases(rs []*models.Release) error

	// PrintLabels prints a list of labels (format-aware).
	PrintLabels(labels []*models.Label) error

	// PrintIssueComments prints a list of issue/PR comments (format-aware).
	PrintIssueComments(comments []*models.Comment) error

	// SetColorMode sets the color output mode (auto, always, never).
	SetColorMode(mode string)

	// GetColorMode returns the current color output mode.
	GetColorMode() string
}

// outputImpl is the private implementation of OutputService.
type outputImpl struct {
	format    Format
	fields    []string
	colorMode string
}

// Ensure outputImpl implements OutputService at compile time
var _ OutputService = (*outputImpl)(nil)

// ProvideService creates and returns an OutputService instance. The default format
// is sourced from ConfigService (OUTPUT_FORMAT via envconfig) when one is
// registered, else it falls back to JSON — no os.Getenv here (guide.golang.config.md,
// ADR 0008). The format default is optional, so a missing ConfigService is a safe
// fallback, not an error (unlike the creds service). Consequence: on the login/logout
// path ConfigService cannot construct (no creds yet), so OUTPUT_FORMAT is ignored
// there and those commands render JSON.
func ProvideService(injector do.Injector) (OutputService, error) {
	format := FormatJSON
	if injector != nil {
		if cfgSvc, err := do.Invoke[config.ConfigService](injector); err == nil {
			format = resolveFormat(cfgSvc.GetOutputFormat())
		}
	}
	return &outputImpl{format: format, colorMode: FieldAuto}, nil
}

// resolveFormat maps the configured output format to a valid Format, defaulting to
// JSON when unset or invalid. The value is sourced from ConfigService (which reads
// OUTPUT_FORMAT via envconfig) — no os.Getenv here (guide.golang.config.md).
func resolveFormat(s string) Format {
	switch Format(s) {
	case FormatJSON, FormatTable, FormatPlain, FormatCSV, FormatMarkdown, FormatYAML, FormatMinimal:
		return Format(s)
	default:
		return FormatJSON
	}
}

// SetColorMode sets the color output mode (auto, always, never).
func (p *outputImpl) SetColorMode(mode string) {
	if mode == "" {
		mode = FieldAuto
	}
	p.colorMode = mode
}

// GetColorMode returns the current color output mode.
func (p *outputImpl) GetColorMode() string {
	if p.colorMode == "" {
		return FieldAuto
	}
	return p.colorMode
}

// colorEnabled reports whether colored output should be emitted given the mode.
// FieldAuto (\"auto\") defers to whether stdout is a terminal.
func (p *outputImpl) colorEnabled() bool {
	switch p.colorMode {
	case "always":
		return true
	case "never":
		return false
	default: // auto
		return isTerminal()
	}
}

// SetFormat sets the output format.
func (p *outputImpl) SetFormat(f Format) {
	p.format = f
}

// GetFormat returns the current output format.
func (p *outputImpl) GetFormat() Format {
	return p.format
}

// SetFields sets the fields to display.
func (p *outputImpl) SetFields(fields []string) {
	p.fields = fields
}

// PrintIssuesWithFields prints issues with specific fields for plain output.
func (p *outputImpl) PrintIssuesWithFields(issues []shared.IssueListItem, fields []string) error {
	for _, issue := range issues {
		line := p.formatIssueLine(issue, fields)
		//nolint:forbidigo // plain text output requires fmt.Println
		fmt.Println(line)
	}
	return nil
}

// formatIssueLine formats a single issue line based on requested fields.
func (p *outputImpl) formatIssueLine(issue shared.IssueListItem, fields []string) string {
	var parts []string

	for _, field := range fields {
		switch field {
		case FieldNum:
			parts = append(parts, strconv.FormatInt(issue.Num, 10))
		case FieldTitle:
			parts = append(parts, issue.Title)
		case FieldState:
			parts = append(parts, "("+issue.State+")")
		case FieldAuthor:
			if issue.Author != "" {
				parts = append(parts, "@"+issue.Author)
			}
		case FieldLabels:
			if len(issue.Labels) > 0 {
				parts = append(parts, "["+joinLabels(issue.Labels)+"]")
			}
		}
	}

	return joinParts(parts)
}

// joinLabels joins labels with comma separator.
func joinLabels(labels []string) string {
	result := ""
	for i, label := range labels {
		if i > 0 {
			result += ","
		}
		result += label
	}
	return result
}

// joinParts joins parts with space separator.
func joinParts(parts []string) string {
	var nonEmptyParts []string
	for _, part := range parts {
		if part != "" {
			nonEmptyParts = append(nonEmptyParts, part)
		}
	}
	return strings.Join(nonEmptyParts, " ")
}

// yesNo renders a boolean as the human-friendly "yes"/"no" label.
func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// Print outputs data as JSON.
func (p *outputImpl) Print(data any) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// PrintError outputs an error message to stderr as JSON.
func (p *outputImpl) PrintError(err error) error {
	errorResp := map[string]string{
		"error": err.Error(),
	}
	encoder := json.NewEncoder(os.Stderr)
	encoder.SetIndent("", "  ")
	return encoder.Encode(errorResp)
}

// PrintSuccess outputs a success message as JSON.
func (p *outputImpl) PrintSuccess(msg string) error {
	successResp := map[string]string{
		FieldStatus: FieldSuccess,
		"message":   msg,
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(successResp)
}

// PrintIssues prints a list of issues with semi-compact keys for LLM efficiency.
func (p *outputImpl) PrintIssues(issues []*models.Issue) error {
	items := shared.MapIssuesToListItems(issues)

	switch p.format {
	case FormatTable:
		return p.printIssuesTable(items)
	case FormatPlain:
		return p.printIssuesPlain(items)
	default:
		return p.printJSON(items)
	}
}

// PrintPullRequests prints a list of PRs with semi-compact keys for LLM efficiency.
func (p *outputImpl) PrintPullRequests(prs []*models.PullRequest) error {
	items := shared.MapPullRequestsToListItems(prs)

	switch p.format {
	case FormatTable:
		return p.printPullRequestsTable(items)
	case FormatPlain:
		return p.printPullRequestsPlain(items)
	default:
		return p.printJSON(items)
	}
}

// printJSON outputs data as JSON.
func (p *outputImpl) printJSON(data any) error {
	return p.Print(data)
}

// printIssuesTable outputs issues in table format.
func (p *outputImpl) printIssuesTable(issues []shared.IssueListItem) error {
	if len(issues) == 0 {
		return nil
	}
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("#", "Title", "State", "Author")
	for _, issue := range issues {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append(
			strconv.FormatInt(issue.Num, 10),
			shared.Truncate(issue.Title, 40),
			issue.State,
			issue.Author,
		)
	}
	return table.Render()
}

// printIssuesPlain outputs issues in plain format.
func (p *outputImpl) printIssuesPlain(issues []shared.IssueListItem) error {
	// If fields are specified, use field-based formatting
	if len(p.fields) > 0 {
		return p.PrintIssuesWithFields(issues, p.fields)
	}

	// Default plain format
	for _, issue := range issues {
		line := strconv.FormatInt(issue.Num, 10) + " " + issue.Title + " (" + issue.State + ")"
		if issue.Author != "" {
			line += " @" + issue.Author
		}
		//nolint:forbidigo // plain text output requires fmt.Println
		fmt.Println(line)
	}
	return nil
}

// printPullRequestsTable outputs PRs in table format.
func (p *outputImpl) printPullRequestsTable(prs []shared.PRListItem) error {
	if len(prs) == 0 {
		return nil
	}
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("#", "Title", "State", "Mergeable")
	for _, pr := range prs {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append(
			strconv.FormatInt(pr.Num, 10),
			shared.Truncate(pr.Title, 40),
			pr.State,
			yesNo(pr.Mergeable),
		)
	}
	return table.Render()
}

// printPullRequestsPlain outputs PRs in plain format.
func (p *outputImpl) printPullRequestsPlain(prs []shared.PRListItem) error {
	// If fields are specified, use field-based formatting
	if len(p.fields) > 0 {
		for _, pr := range prs {
			line := p.formatPullRequestLine(pr, p.fields)
			//nolint:forbidigo // plain text output requires fmt.Println
			fmt.Println(line)
		}
		return nil
	}

	// Default plain format
	for _, pr := range prs {
		line := strconv.FormatInt(pr.Num, 10) + " " + pr.Title + " (" + pr.State + ", mergeable:" + yesNo(pr.Mergeable) + ")"
		//nolint:forbidigo // plain text output requires fmt.Println
		fmt.Println(line)
	}
	return nil
}

// formatPullRequestLine formats a single PR line based on requested fields.
func (p *outputImpl) formatPullRequestLine(pr shared.PRListItem, fields []string) string {
	var parts []string

	for _, field := range fields {
		switch field {
		case FieldNum:
			parts = append(parts, strconv.FormatInt(pr.Num, 10))
		case FieldTitle:
			parts = append(parts, pr.Title)
		case FieldState:
			parts = append(parts, "("+pr.State+")")
		case FieldMergeable:
			parts = append(parts, "mergeable:"+yesNo(pr.Mergeable))
		case FieldAssignee:
			if pr.Assignee != "" {
				parts = append(parts, "@"+pr.Assignee)
			}
		case FieldLabels:
			if len(pr.Labels) > 0 {
				parts = append(parts, "["+joinLabels(pr.Labels)+"]")
			}
		}
	}

	return joinParts(parts)
}

// PrintIssueView prints a single issue view with format support.
func (p *outputImpl) PrintIssueView(issue shared.IssueViewResponse) error {
	switch p.format {
	case FormatTable:
		return p.printIssueViewTable(issue)
	case FormatPlain:
		return p.printIssueViewPlain(issue)
	default:
		return p.printJSON(issue)
	}
}

// printIssueViewTable outputs an issue view in table format.
func (p *outputImpl) printIssueViewTable(issue shared.IssueViewResponse) error {
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("Field", "Value")
	//nolint:errcheck // table append errors are non-critical for CLI output
	table.Append("#", strconv.FormatInt(issue.Num, 10))
	//nolint:errcheck // table append errors are non-critical for CLI output
	table.Append("Title", issue.Title)
	//nolint:errcheck // table append errors are non-critical for CLI output
	table.Append("State", issue.State)
	if issue.Author != "" {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append("Author", issue.Author)
	}
	if len(issue.Labels) > 0 {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append("Labels", joinLabels(issue.Labels))
	}
	if issue.Body != "" {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append("Body", shared.Truncate(issue.Body, 60))
	}
	return table.Render()
}

// printIssueViewPlain outputs an issue view in plain format.
func (p *outputImpl) printIssueViewPlain(issue shared.IssueViewResponse) error {
	//nolint:forbidigo // plain text output requires fmt.Printf
	fmt.Printf("#%d %s (%s)\n", issue.Num, issue.Title, issue.State)
	if issue.Author != "" {
		//nolint:forbidigo // plain text output requires fmt.Printf
		fmt.Printf("Author: %s\n", issue.Author)
	}
	if len(issue.Labels) > 0 {
		//nolint:forbidigo // plain text output requires fmt.Printf
		fmt.Printf("Labels: %s\n", joinLabels(issue.Labels))
	}
	if issue.Body != "" {
		//nolint:forbidigo // plain text output requires fmt.Printf
		fmt.Printf("\n%s\n", issue.Body)
	}
	return nil
}

// PrintPRView prints a single PR view with format support.
func (p *outputImpl) PrintPRView(pr shared.PRViewResponse) error {
	switch p.format {
	case FormatTable:
		return p.printPRViewTable(pr)
	case FormatPlain:
		return p.printPRViewPlain(pr)
	default:
		return p.printJSON(pr)
	}
}

// printPRViewTable outputs a PR view in table format.
func (p *outputImpl) printPRViewTable(pr shared.PRViewResponse) error {
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("Field", "Value")
	//nolint:errcheck // table append errors are non-critical for CLI output
	table.Append("#", strconv.FormatInt(pr.Num, 10))
	//nolint:errcheck // table append errors are non-critical for CLI output
	table.Append("Title", pr.Title)
	//nolint:errcheck // table append errors are non-critical for CLI output
	table.Append("State", pr.State)
	if pr.Author != "" {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append("Author", pr.Author)
	}
	//nolint:errcheck // table append errors are non-critical for CLI output
	table.Append("Merged", strconv.FormatBool(pr.Merged))
	//nolint:errcheck // table append errors are non-critical for CLI output
	table.Append("Mergeable", strconv.FormatBool(pr.Mergeable))
	if pr.Head != "" {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append("Head", pr.Head)
	}
	if pr.Base != "" {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append("Base", pr.Base)
	}
	if pr.Body != "" {
		//nolint:errcheck // table append errors are non-critical for CLI output
		table.Append("Body", shared.Truncate(pr.Body, 60))
	}
	return table.Render()
}

// printPRViewPlain outputs a PR view in plain format.
func (p *outputImpl) printPRViewPlain(pr shared.PRViewResponse) error {
	//nolint:forbidigo // plain text output requires fmt.Println
	//nolint:forbidigo // plain text output requires fmt.Printf
	fmt.Printf("#%d %s (%s)\n", pr.Num, pr.Title, pr.State)
	if pr.Author != "" {
		//nolint:forbidigo // plain text output requires fmt.Printf
		fmt.Printf("Author: %s\n", pr.Author)
	}
	//nolint:forbidigo // plain text output requires fmt.Printf
	fmt.Printf("Merged: %v, Mergeable: %v\n", pr.Merged, pr.Mergeable)
	if pr.Head != "" && pr.Base != "" {
		//nolint:forbidigo // plain text output requires fmt.Printf
		fmt.Printf("Branch: %s -> %s\n", pr.Head, pr.Base)
	}
	if pr.Body != "" {
		//nolint:forbidigo // plain text output requires fmt.Printf
		fmt.Printf("\n%s\n", pr.Body)
	}
	return nil
}
