// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import (
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"
)

// ParseRepoRef parses a repository reference in owner/repo format.
func ParseRepoRef(ref string) (owner, repo string, err error) {
	parts := strings.Split(ref, "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid repository format: %s (expected owner/repo)", ref)
	}
	return parts[0], parts[1], nil
}

// RepoFlag returns the common --repo flag definition.
var RepoFlag = &cli.StringFlag{
	Name:    Repo,
	Usage:   "Repository in owner/repo format",
	Sources: cli.EnvVars("FORGEJO_REPO"),
}

// Common limit for list commands
const DefaultLimit = 5

// AllFlag returns all results, ignoring limit.
var AllFlag = &cli.BoolFlag{
	Name:  "all",
	Usage: "Fetch all results (ignores --limit)",
}

// OutputFlag selects output format.
var OutputFlag = &cli.StringFlag{
	Name:    "output",
	Aliases: []string{"o"},
	Usage:   "Output format: json, table, plain",
	Value:   "json",
}

// FieldsFlag selects which fields to display.
var FieldsFlag = &cli.StringFlag{
	Name:  "fields",
	Usage: "Comma-separated fields to display (num,title,state,author,labels,body)",
}

// SearchFlag filters by text search.
var SearchFlag = &cli.StringFlag{
	Name:  "search",
	Usage: "Search in title and body",
}

// AuthorFlag filters by author username.
var AuthorFlag = &cli.StringFlag{
	Name:  "author",
	Usage: "Filter by author username",
}

// NoHintsFlag disables hint output.
var NoHintsFlag = &cli.BoolFlag{
	Name:  "no-hints",
	Usage: "Disable hint output",
}

// DeepFlag shows full detail for a resource (e.g. dependency chains with states).
var DeepFlag = &cli.BoolFlag{
	Name:  "deep",
	Usage: "Show full detail (e.g. dependency chain with issue states)",
}

// DryRunFlag previews what a write operation would do without performing it.
var DryRunFlag = &cli.BoolFlag{
	Name:  "dry-run",
	Usage: "Preview the operation without making any changes",
}

// ConfirmFlag requires an interactive confirmation prompt before destructive actions.
var ConfirmFlag = &cli.BoolFlag{
	Name:  "confirm",
	Usage: "Require interactive confirmation before running",
}

// YesFlag skips interactive confirmation prompts (auto-confirm).
var YesFlag = &cli.BoolFlag{
	Name:    "yes",
	Aliases: []string{"y"},
	Usage:   "Skip confirmation prompts (auto-confirm)",
}

// ProgressFlag shows progress feedback for long-running or bulk operations.
var ProgressFlag = &cli.BoolFlag{
	Name:  "progress",
	Usage: "Show progress feedback for long-running operations",
}

// ColorFlag controls colored output: auto (default, TTY-aware), always, or never.
var ColorFlag = &cli.StringFlag{
	Name:  "color",
	Usage: "Color output: auto, always, or never",
	Value: "auto",
}

// DataFlag is the value to set for a secret or variable (write commands).
var DataFlag = &cli.StringFlag{
	Name:     "data",
	Usage:    "Value to set",
	Required: true,
}

// LimitFlag returns the standard --limit flag with the given default value.
func LimitFlag(def int) *cli.IntFlag {
	return &cli.IntFlag{
		Name:  "limit",
		Usage: "Maximum results per page (ignored with --all)",
		Value: def,
	}
}

// PageFlag returns the standard --page flag (1-based).
func PageFlag() *cli.IntFlag {
	return &cli.IntFlag{
		Name:  "page",
		Usage: "Page number (1-based)",
		Value: 1,
	}
}

// ArtifactNameFlag filters action artifacts by name (case-sensitive). Shared by
// `actions artifacts list` and `actions runs artifacts` (plan 0001 W4).
var ArtifactNameFlag = &cli.StringFlag{
	Name:  "name",
	Usage: "Filter by artifact name (case-sensitive)",
}
