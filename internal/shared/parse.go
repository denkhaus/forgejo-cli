// Package shared provides common utilities for forgejo-cli commands.
//
//nolint:revive // shared is a common convention for utility packages
package shared

import "strconv"

// ParseIndex parses an issue/PR index from a string.
func ParseIndex(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}

// StringsToAny converts a string slice to []any.
func StringsToAny(s []string) []any {
	result := make([]any, len(s))
	for i, v := range s {
		result[i] = v
	}
	return result
}
