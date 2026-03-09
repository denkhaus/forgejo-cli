package hint

import (
	"errors"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/samber/do/v2"
)

// setupTestConfig sets required env vars for config service
func setupTestConfig(t *testing.T) {
	t.Setenv("FORGEJO_URL", "https://test.example.com")
	t.Setenv("FORGEJO_TOKEN", "test-token")
}

func TestProvideService(t *testing.T) {
	setupTestConfig(t)
	injector := do.New()
	do.Provide(injector, config.ProvideService)

	svc, err := ProvideService(injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

	// Verify interface compliance
	var _ = svc
}

func TestHintServiceSetEnabled(t *testing.T) {
	setupTestConfig(t)
	injector := do.New()
	do.Provide(injector, config.ProvideService)

	svc, err := ProvideService(injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

	// In test environment, stdout is piped, so hints are disabled by TTY detection
	// We need to explicitly enable them for testing
	svc.SetEnabled(true)

	// Now should be enabled
	if !svc.IsEnabled() {
		t.Error("Hints should be enabled after SetEnabled(true)")
	}

	// Disable hints
	svc.SetEnabled(false)
	if svc.IsEnabled() {
		t.Error("Hints should be disabled after SetEnabled(false)")
	}

	// Re-enable hints
	svc.SetEnabled(true)
	if !svc.IsEnabled() {
		t.Error("Hints should be enabled after SetEnabled(true)")
	}
}

func TestHintServiceGetHint(t *testing.T) {
	setupTestConfig(t)
	injector := do.New()
	do.Provide(injector, config.ProvideService)

	svc, err := ProvideService(injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

	// Enable hints for testing (TTY detection disables them in test env)
	svc.SetEnabled(true)

	tests := []struct {
		name    string
		err     error
		wantLen bool // true if hint should have content
	}{
		{
			name:    "input error - invalid",
			err:     errors.New("invalid input"),
			wantLen: true,
		},
		{
			name:    "input error - required",
			err:     errors.New("field is required"),
			wantLen: true,
		},
		{
			name:    "input error - missing",
			err:     errors.New("missing parameter"),
			wantLen: true,
		},
		{
			name:    "input error - bad request",
			err:     errors.New("bad request"),
			wantLen: true,
		},
		{
			name:    "not found error",
			err:     errors.New("resource not found"),
			wantLen: true,
		},
		{
			name:    "not found error - 404",
			err:     errors.New("404 error"),
			wantLen: true,
		},
		{
			name:    "permission error - forbidden",
			err:     errors.New("forbidden access"),
			wantLen: true,
		},
		{
			name:    "permission error - unauthorized",
			err:     errors.New("unauthorized access"),
			wantLen: true,
		},
		{
			name:    "permission error - 401",
			err:     errors.New("401 error"),
			wantLen: true,
		},
		{
			name:    "permission error - 403",
			err:     errors.New("403 error"),
			wantLen: true,
		},
		{
			name:    "permission error - permission denied",
			err:     errors.New("permission denied"),
			wantLen: true,
		},
		{
			name:    "config error - token",
			err:     errors.New("token is invalid"),
			wantLen: true,
		},
		{
			name:    "config error - url",
			err:     errors.New("url is malformed"),
			wantLen: true,
		},
		{
			name:    "config error - config",
			err:     errors.New("config error"),
			wantLen: true,
		},
		{
			name:    "api error - rate limit",
			err:     errors.New("rate limit exceeded"),
			wantLen: true,
		},
		{
			name:    "api error - 500",
			err:     errors.New("500 internal server error"),
			wantLen: true,
		},
		{
			name:    "api error - 502",
			err:     errors.New("502 bad gateway"),
			wantLen: true,
		},
		{
			name:    "api error - 503",
			err:     errors.New("503 service unavailable"),
			wantLen: true,
		},
		{
			name:    "unknown error - no hint",
			err:     errors.New("some random error"),
			wantLen: false,
		},
		{
			name:    "nil error - no hint",
			err:     nil,
			wantLen: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := HintContext{
				Command:  "test",
				Resource: "test-resource",
			}

			hint := svc.GetHint(tt.err, ctx)
			if tt.wantLen && hint == "" {
				t.Errorf("GetHint() returned empty hint for error: %v", tt.err)
			}
			if !tt.wantLen && hint != "" {
				t.Errorf("GetHint() returned hint for unknown error: %v, got: %v", tt.err, hint)
			}
		})
	}
}

func TestHintServiceDisabled(t *testing.T) {
	setupTestConfig(t)
	injector := do.New()
	do.Provide(injector, config.ProvideService)

	svc, err := ProvideService(injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

	// Disable hints
	svc.SetEnabled(false)

	ctx := HintContext{
		Command:  "test",
		Resource: "test-resource",
	}

	hint := svc.GetHint(errors.New("test error"), ctx)
	if hint != "" {
		t.Errorf("GetHint() should return empty string when disabled, got: %v", hint)
	}
}

func TestGetInputHint(t *testing.T) {
	setupTestConfig(t)
	injector := do.New()
	do.Provide(injector, config.ProvideService)

	svc, err := ProvideService(injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

	// Enable hints for testing (TTY detection disables them in test env)
	svc.SetEnabled(true)

	tests := []struct {
		name    string
		command string
		want    string
	}{
		{
			name:    "issue view command",
			command: "issue view",
			want:    "Issue/PR index must be a number",
		},
		{
			name:    "pr view command",
			command: "pr view",
			want:    "Issue/PR index must be a number",
		},
		{
			name:    "issue create command",
			command: "issue create",
			want:    "Missing required flags",
		},
		{
			name:    "pr create command",
			command: "pr create",
			want:    "Missing required flags",
		},
		{
			name:    "issue label command",
			command: "issue label",
			want:    "Labels can be specified by name or ID",
		},
		{
			name:    "pr label command",
			command: "pr label",
			want:    "Labels can be specified by name or ID",
		},
		{
			name:    "repo view command",
			command: "repo view",
			want:    "Repository must be specified as owner/repo",
		},
		{
			name:    "branch create command",
			command: "branch create",
			want:    "Branch name is required",
		},
		{
			name:    "unknown command",
			command: "unknown",
			want:    "Check command syntax",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := HintContext{
				Command: tt.command,
			}
			hint := svc.GetHint(errors.New("invalid input"), ctx)
			if hint == "" {
				t.Errorf("GetHint() returned empty hint for command: %s", tt.command)
			}
		})
	}
}

func TestGetNotFoundHint(t *testing.T) {
	setupTestConfig(t)
	injector := do.New()
	do.Provide(injector, config.ProvideService)

	svc, err := ProvideService(injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

	// Enable hints for testing (TTY detection disables them in test env)
	svc.SetEnabled(true)

	tests := []struct {
		name      string
		resource  string
		available []string
		want      string
	}{
		{
			name:      "with available options",
			resource:  "test",
			available: []string{"option1", "option2"},
			want:      "Available options:",
		},
		{
			name:     "issue resource",
			resource: "issue",
			want:     "Issue not found",
		},
		{
			name:     "pull request resource",
			resource: "pull request",
			want:     "Pull request not found",
		},
		{
			name:     "repository resource",
			resource: "repository",
			want:     "Repository not found",
		},
		{
			name:     "label resource",
			resource: "label",
			want:     "Label not found",
		},
		{
			name:     "branch resource",
			resource: "branch",
			want:     "Branch not found",
		},
		{
			name:     "unknown resource",
			resource: "unknown",
			want:     "Resource not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := HintContext{
				Resource:  tt.resource,
				Available: tt.available,
			}
			hint := svc.GetHint(errors.New("not found"), ctx)
			if hint == "" {
				t.Errorf("GetHint() returned empty hint for resource: %s", tt.resource)
			}
		})
	}
}

func TestGetPermissionHint(t *testing.T) {
	setupTestConfig(t)
	injector := do.New()
	do.Provide(injector, config.ProvideService)

	svc, err := ProvideService(injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

	// Enable hints for testing (TTY detection disables them in test env)
	svc.SetEnabled(true)

	tests := []struct {
		name    string
		command string
		want    string
	}{
		{
			name:    "issue create command",
			command: "issue create",
			want:    "don't have write access",
		},
		{
			name:    "pr create command",
			command: "pr create",
			want:    "don't have write access",
		},
		{
			name:    "repo create command",
			command: "repo create",
			want:    "don't have write access",
		},
		{
			name:    "issue update command",
			command: "issue update",
			want:    "don't have permission to modify",
		},
		{
			name:    "pr update command",
			command: "pr update",
			want:    "don't have permission to modify",
		},
		{
			name:    "label add command",
			command: "label add",
			want:    "don't have permission to manage labels",
		},
		{
			name:    "label remove command",
			command: "label remove",
			want:    "don't have permission to manage labels",
		},
		{
			name:    "unknown command",
			command: "unknown",
			want:    "Permission denied",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := HintContext{
				Command: tt.command,
			}
			hint := svc.GetHint(errors.New("forbidden"), ctx)
			if hint == "" {
				t.Errorf("GetHint() returned empty hint for command: %s", tt.command)
			}
		})
	}
}

func TestGetConfigHint(t *testing.T) {
	setupTestConfig(t)
	injector := do.New()
	do.Provide(injector, config.ProvideService)

	svc, err := ProvideService(injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

	// Enable hints for testing (TTY detection disables them in test env)
	svc.SetEnabled(true)

	ctx := HintContext{
		Command: "test",
	}
	hint := svc.GetHint(errors.New("token error"), ctx)
	if hint == "" {
		t.Error("GetHint() returned empty hint for config error")
	}
	if hint != "" && !containsAll(hint, "FORGEJO_URL", "FORGEJO_TOKEN") {
		t.Errorf("GetHint() should mention FORGEJO_URL and FORGEJO_TOKEN, got: %s", hint)
	}
}

func TestGetAPIHint(t *testing.T) {
	setupTestConfig(t)
	injector := do.New()
	do.Provide(injector, config.ProvideService)

	svc, err := ProvideService(injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

	// Enable hints for testing (TTY detection disables them in test env)
	svc.SetEnabled(true)

	ctx := HintContext{
		Command: "test",
	}
	hint := svc.GetHint(errors.New("rate limit exceeded"), ctx)
	if hint == "" {
		t.Error("GetHint() returned empty hint for API error")
	}
	if hint != "" && !containsAll(hint, "API error") {
		t.Errorf("GetHint() should mention API error, got: %s", hint)
	}
}

// containsAll checks if the string contains all substrings
func containsAll(s string, substrs ...string) bool {
	for _, substr := range substrs {
		if !contains(s, substr) {
			return false
		}
	}
	return true
}

// contains checks if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)))
}

// findSubstring is a simple substring search
func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
