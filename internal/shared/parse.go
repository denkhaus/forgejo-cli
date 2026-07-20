// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import (
	"fmt"
	"strconv"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/denkhaus/forgejo-cli/internal/constants"
)

// ParseIndex parses an issue/PR index from a string.
func ParseIndex(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

// ParseDate parses a date in common formats (date-only or RFC3339).
func ParseDate(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid date format: %s (use YYYY-MM-DD or RFC3339)", s)
}

// CommandContext holds parsed command context information.
type CommandContext struct {
	Owner   string
	Repo    string
	Index   int64
	RepoRef string
	Cmd     *cli.Command
}

// ParseCommandContext parses common command context from a CLI command.
// This reduces code duplication across command files.
//
// Parameters:
//   - cmd: The CLI command to parse context from
//   - requiresIndex: Whether the command requires an index argument (e.g., PR number)
//
// Returns:
//   - *CommandContext: The parsed context
//   - error: If parsing fails or required fields are missing
//
// Example:
//
//	ctx, err := shared.ParseCommandContext(cmd, true)
//	if err != nil {
//		return cli.Exit(err.Error(), 1)
//	}
//	// Use ctx.Owner, ctx.Repo, ctx.Index, etc.
func ParseCommandContext(cmd *cli.Command, requiresIndex bool) (*CommandContext, error) {
	ctx := &CommandContext{Cmd: cmd}

	// Parse repository reference
	ctx.RepoRef = cmd.String("repo")
	if ctx.RepoRef == "" {
		return nil, fmt.Errorf("repository is required (use --repo or FORGEJO_REPO)")
	}

	var err error
	ctx.Owner, ctx.Repo, err = ParseRepoRef(ctx.RepoRef)
	if err != nil {
		return nil, err
	}

	// Parse index if required
	if requiresIndex {
		if cmd.NArg() == 0 {
			return nil, fmt.Errorf("%s number is required", getResourceType(cmd))
		}
		ctx.Index, err = ParseIndex(cmd.Args().First())
		if err != nil {
			return nil, fmt.Errorf("invalid %s number: %w", getResourceType(cmd), err)
		}
	}

	return ctx, nil
}

// getResourceType returns the resource type based on the command name.
// Used for error messages in ParseCommandContext.
func getResourceType(cmd *cli.Command) string {
	// Use command name as fallback - caller can customize message
	switch cmd.Name {
	case constants.View, Close, constants.Comment, Merge:
		return "PR"
	case constants.List:
		return Resource
	default:
		return Resource
	}
}
