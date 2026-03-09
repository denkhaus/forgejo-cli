// Package output provides JSON output formatting for the CLI (LLM-optimized).
package output

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/olekukonko/tablewriter"
	"github.com/samber/do/v2"
)

// Format represents an output format.
type Format string

const (
	FormatJSON  Format = "json"
	FormatTable Format = "table"
	FormatPlain Format = "plain"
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

	// SetFormat sets the output format
	SetFormat(f Format)

	// GetFormat returns the current output format
	GetFormat() Format
}

// outputImpl is the private implementation of OutputService.
type outputImpl struct {
	format Format
}

// Ensure outputImpl implements OutputService at compile time
var _ OutputService = (*outputImpl)(nil)

// ProvideService creates and returns an OutputService instance.
func ProvideService(_ do.Injector) (OutputService, error) {
	return &outputImpl{format: FormatJSON}, nil
}

// SetFormat sets the output format.
func (p *outputImpl) SetFormat(f Format) {
	p.format = f
}

// GetFormat returns the current output format.
func (p *outputImpl) GetFormat() Format {
	return p.format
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
		"status":  "success",
		"message": msg,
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
		table.Append(
			strconv.FormatInt(issue.Num, 10),
			truncate(issue.Title, 40),
			issue.State,
			issue.Author,
		)
	}
	return table.Render()
}

// printIssuesPlain outputs issues in plain format.
func (p *outputImpl) printIssuesPlain(issues []shared.IssueListItem) error {
	for _, issue := range issues {
		line := strconv.FormatInt(issue.Num, 10) + " " + issue.Title + " (" + issue.State + ")"
		if issue.Author != "" {
			line += " @" + issue.Author
		}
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
		mergeable := "no"
		if pr.Mergeable {
			mergeable = "yes"
		}
		table.Append(
			strconv.FormatInt(pr.Num, 10),
			truncate(pr.Title, 40),
			pr.State,
			mergeable,
		)
	}
	return table.Render()
}

// printPullRequestsPlain outputs PRs in plain format.
func (p *outputImpl) printPullRequestsPlain(prs []shared.PRListItem) error {
	for _, pr := range prs {
		mergeable := "no"
		if pr.Mergeable {
			mergeable = "yes"
		}
		line := strconv.FormatInt(pr.Num, 10) + " " + pr.Title + " (" + pr.State + ", mergeable:" + mergeable + ")"
		fmt.Println(line)
	}
	return nil
}

// truncate truncates a string to maxLen characters.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
