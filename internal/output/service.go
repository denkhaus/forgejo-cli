// Package output provides JSON output formatting for the CLI (LLM-optimized).
package output

import (
	"encoding/json"
	"os"

	"github.com/samber/do/v2"
)

// CompactKeyMapping defines the mapping from full keys to semi-compact keys.
// This reduces token usage for LLM consumers while maintaining clarity.
var CompactKeyMapping = map[string]string{
	"number":       "num",
	"dependencies": "deps",
	"comments": "comments",
	"files":    "files",
	"commits":  "commits",
	"mergeable": "mergeable",
	"created": "created",
	"updated": "updated",
	"assignee": "assignee",
	"milestone": "milestone",
	"body": "body",
	"title": "title",
	"state": "state",
	"labels": "labels",
}

// OutputService defines the interface for output formatting.
type OutputService interface {
	// Print outputs data as JSON
	Print(data any) error

	// PrintError outputs an error message to stderr as JSON
	PrintError(err error) error

	// PrintSuccess outputs a success message as JSON
	PrintSuccess(msg string) error
}

// outputImpl is the private implementation of OutputService.
type outputImpl struct{}

// Ensure outputImpl implements OutputService at compile time
var _ OutputService = (*outputImpl)(nil)

// ProvideService creates and returns an OutputService instance.
func ProvideService(_ do.Injector) (OutputService, error) {
	return &outputImpl{}, nil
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
