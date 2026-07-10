// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import (
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"
)

// levenshtein returns the edit distance between two strings.
// Used to power "did you mean?" suggestions for mistyped flags and values.
func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}

	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			del := prev[j] + 1
			ins := curr[j-1] + 1
			sub := prev[j-1] + cost
			curr[j] = min(del, min(ins, sub))
		}
		prev, curr = curr, prev
	}

	return prev[lb]
}

// SuggestFlag returns a "did you mean?" suggestion for a typed flag name against
// the set of defined flag names. Returns "" when no close match exists.
// A match is considered close enough when its edit distance is at most half the
// typed length (rounded up), with a hard cap of 3.
func SuggestFlag(typed string, defined []string) string {
	if typed == "" || len(defined) == 0 {
		return ""
	}

	best := ""
	bestDist := -1
	threshold := (len(typed) + 1) / 2
	if threshold > 3 {
		threshold = 3
	}

	for _, name := range defined {
		dist := levenshtein(strings.ToLower(typed), strings.ToLower(name))
		if bestDist == -1 || dist < bestDist {
			best = name
			bestDist = dist
		}
	}

	if bestDist >= 0 && bestDist <= threshold {
		return best
	}
	return ""
}

// SuggestValue returns a "did you mean?" suggestion for a typed value (e.g. an
// enum like a state or merge style) against the allowed values.
func SuggestValue(typed string, allowed []string) string {
	return SuggestFlag(typed, allowed)
}

// UsageSnippet builds a short usage hint for a command, e.g.
// "forgejo issue list --repo owner/repo". It falls back to the help line when no
// flags are present.
func UsageSnippet(cmd *cli.Command) string {
	if cmd == nil {
		return ""
	}
	name := strings.TrimSpace(cmd.FullName())
	flags := commandFlagNames(cmd)
	if len(flags) == 0 {
		return fmt.Sprintf("forgejo %s --help", name)
	}
	return fmt.Sprintf("forgejo %s --%s ...", name, flags[0])
}

// commandFlagNames returns the primary names of all flags declared on the command.
func commandFlagNames(cmd *cli.Command) []string {
	var names []string
	for _, f := range cmd.Flags {
		for _, n := range f.Names() {
			if n != "" {
				names = append(names, n)
				break
			}
		}
	}
	return names
}

// ExitWithHint wraps an error as a cli.Exit error with code 1, appending a usage
// hint when available. Returns nil when err is nil so callers can write
// `return shared.ExitWithHint(err, cmd)`.
func ExitWithHint(err error, cmd *cli.Command) error {
	if err == nil {
		return nil
	}
	snippet := UsageSnippet(cmd)
	msg := err.Error()
	if snippet != "" {
		msg = msg + "\nHint: see " + snippet
	}
	return cli.Exit(msg, 1)
}
