// Package hint provides context-aware hints for CLI errors.
package hint

import (
	"fmt"
	"strings"

	"github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/samber/do/v2"
)

// HintCategory represents the category of hint to provide.
type HintCategory string

// Hint category constants for classifying different types of hints.
const (
	HintCategoryInput      HintCategory = "input"
	HintCategoryNotFound   HintCategory = "not_found"
	HintCategoryPermission HintCategory = "permission"
	HintCategoryAPI        HintCategory = "api"
	HintCategoryConfig     HintCategory = "config"
)

// HintContext provides context for generating relevant hints.
type HintContext struct {
	Command   string         // The command being executed
	Args      map[string]any // Command arguments
	Resource  string         // The resource being accessed
	Available []string       // Available options for the resource
}

// HintService defines the interface for providing context-aware hints.
type HintService interface {
	// GetHint returns a helpful hint based on the error and context
	GetHint(err error, context HintContext) string

	// SetEnabled enables or disables hint output
	SetEnabled(enabled bool)

	// IsEnabled returns whether hints are enabled
	IsEnabled() bool
}

// hintImpl is the private implementation of HintService.
type hintImpl struct {
	enabled bool
}

// Ensure hintImpl implements HintService at compile time
var _ HintService = (*hintImpl)(nil)

// ProvideService creates and returns a HintService instance.
func ProvideService(injector do.Injector) (HintService, error) {
	cfg := do.MustInvoke[config.ConfigService](injector)

	// Auto-detect: disable hints if non-interactive or NO_HINTS env set
	enabled := cfg.IsHintsEnabled() && IsInteractive()

	return &hintImpl{enabled: enabled}, nil
}

// SetEnabled enables or disables hint output.
func (p *hintImpl) SetEnabled(enabled bool) {
	p.enabled = enabled
}

// IsEnabled returns whether hints are enabled.
func (p *hintImpl) IsEnabled() bool {
	return p.enabled
}

// GetHint returns a helpful hint based on the error and context.
func (p *hintImpl) GetHint(err error, context HintContext) string {
	if !p.enabled || err == nil {
		return ""
	}

	errMsg := err.Error()

	// Input validation hints
	if strings.Contains(errMsg, "invalid") || strings.Contains(errMsg, "required") ||
		strings.Contains(errMsg, "missing") || strings.Contains(errMsg, "bad request") {
		return p.getInputHint(context)
	}

	// Not found hints
	if strings.Contains(errMsg, "not found") || strings.Contains(errMsg, "404") {
		return p.getNotFoundHint(context)
	}

	// Permission/authorization hints
	if strings.Contains(errMsg, "unauthorized") || strings.Contains(errMsg, "forbidden") ||
		strings.Contains(errMsg, "permission") || strings.Contains(errMsg, "401") ||
		strings.Contains(errMsg, "403") {
		return p.getPermissionHint(context)
	}

	// Config hints
	if strings.Contains(errMsg, "token") || strings.Contains(errMsg, "url") ||
		strings.Contains(errMsg, "config") {
		return p.getConfigHint(context)
	}

	// API hints for rate limiting, server errors, etc.
	if strings.Contains(errMsg, "rate limit") || strings.Contains(errMsg, "500") ||
		strings.Contains(errMsg, "502") || strings.Contains(errMsg, "503") {
		return p.getAPIHint(context)
	}

	return ""
}

// getInputHint returns hints for input validation errors.
func (p *hintImpl) getInputHint(context HintContext) string {
	switch context.Command {
	case "issue view", "pr view":
		return "Issue/PR index must be a number. Example: forgejo " + context.Command + " 123"
	case "issue create", "pr create":
		return "Missing required flags. Example: forgejo " + context.Command + " --title 'Title' --body 'Description'"
	case "issue label", "pr label":
		return "Labels can be specified by name or ID. Example: forgejo " + context.Command + " 123 --add bug,feature"
	case "repo view":
		return "Repository must be specified as owner/repo. Example: forgejo repo view owner/repo"
	case "branch create":
		return "Branch name is required. Example: forgejo branch create new-branch --ref main"
	default:
		return fmt.Sprintf("Check command syntax: forgejo %s --help", context.Command)
	}
}

// getNotFoundHint returns hints for resource not found errors.
func (p *hintImpl) getNotFoundHint(context HintContext) string {
	if len(context.Available) > 0 {
		return fmt.Sprintf("Available options: %s", strings.Join(context.Available, ", "))
	}

	switch context.Resource {
	case "issue":
		return "Issue not found. Verify the issue number and repository."
	case "pull request":
		return "Pull request not found. Verify the PR number and repository."
	case "repository":
		return "Repository not found. Verify the owner/repo format and that you have access."
	case "label":
		return "Label not found. Use 'forgejo repo labels' to list available labels."
	case "branch":
		return "Branch not found. Use 'forgejo branch list' to see available branches."
	default:
		return fmt.Sprintf("Resource not found in %s. Verify it exists and you have access.", context.Resource)
	}
}

// getPermissionHint returns hints for permission errors.
func (p *hintImpl) getPermissionHint(context HintContext) string {
	switch context.Command {
	case "issue create", "pr create", "repo create":
		return "You don't have write access to this repository. Check your permissions."
	case "issue update", "pr update":
		return "You don't have permission to modify this resource. Check your permissions."
	case "label add", "label remove":
		return "You don't have permission to manage labels. Check your repository permissions."
	default:
		return "Permission denied. Verify your token has the required scopes."
	}
}

// getConfigHint returns hints for configuration errors.
func (p *hintImpl) getConfigHint(_ HintContext) string {
	return `Configuration missing. Set required environment variables:
  FORGEJO_URL    - Forgejo server URL (e.g., https://codeberg.org)
  FORGEJO_TOKEN  - API token with appropriate scopes

Generate a token at: FORGEJO_URL/user/settings/applications`
}

// getAPIHint returns hints for API errors.
func (p *hintImpl) getAPIHint(_ HintContext) string {
	return "API error occurred. The server may be temporarily unavailable or rate-limited. Try again later."
}
