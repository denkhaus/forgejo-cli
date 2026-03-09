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
	Name:    "repo",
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
