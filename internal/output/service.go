// Package output provides output formatting for the CLI (JSON/Text).
package output

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/samber/do/v2"
)

// OutputService defines the interface for output formatting.
type OutputService interface {
	// Print outputs data in the configured format (JSON or text)
	Print(data any) error

	// PrintError outputs an error message to stderr
	PrintError(err error) error

	// PrintSuccess outputs a success message
	PrintSuccess(msg string) error

	// SetJSONMode enables or disables JSON output mode
	SetJSONMode(enabled bool)

	// IsJSONMode returns whether JSON mode is enabled
	IsJSONMode() bool
}

// outputImpl is the private implementation of OutputService.
type outputImpl struct {
	jsonMode bool
}

// Ensure outputImpl implements OutputService at compile time
var _ OutputService = (*outputImpl)(nil)

// ProvideService creates and returns an OutputService instance.
func ProvideService(injector do.Injector) (OutputService, error) {
	cfg := do.MustInvoke[config.ConfigService](injector)
	return &outputImpl{
		jsonMode: cfg.GetOutputFormat() == "json",
	}, nil
}

// SetJSONMode enables or disables JSON output mode.
func (p *outputImpl) SetJSONMode(enabled bool) {
	p.jsonMode = enabled
}

// IsJSONMode returns whether JSON mode is enabled.
func (p *outputImpl) IsJSONMode() bool {
	return p.jsonMode
}

// Print outputs data in the configured format.
func (p *outputImpl) Print(data any) error {
	if p.jsonMode {
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(data)
	}
	_, err := fmt.Fprintln(os.Stdout, data)
	return err
}

// PrintError outputs an error message to stderr.
func (p *outputImpl) PrintError(err error) error {
	if p.jsonMode {
		errorResp := map[string]string{
			"error": err.Error(),
		}
		encoder := json.NewEncoder(os.Stderr)
		encoder.SetIndent("", "  ")
		return encoder.Encode(errorResp)
	}
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	return nil
}

// PrintSuccess outputs a success message.
func (p *outputImpl) PrintSuccess(msg string) error {
	if p.jsonMode {
		successResp := map[string]string{
			"status":  "success",
			"message": msg,
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(successResp)
	}
	_, err := fmt.Fprintln(os.Stdout, msg)
	return err
}
