package shared

import "strings"

// BulkApply applies an operation to each item, returning the number of items
// successfully affected plus any per-item errors. Errors do not abort the batch
// unless stopOnError is true, so callers can report a preview of what succeeded
// and what failed.
func BulkApply[T any](items []T, op func(T) error, stopOnError bool) (affected int, errs []error) {
	for _, item := range items {
		if err := op(item); err != nil {
			errs = append(errs, err)
			if stopOnError {
				return affected, errs
			}
			continue
		}
		affected++
	}
	return affected, errs
}

// ParseIDList splits a comma-separated string of identifiers (numbers or names)
// into trimmed, non-empty tokens. Used by bulk commands that accept a list.
func ParseIDList(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			result = append(result, t)
		}
	}
	return result
}
