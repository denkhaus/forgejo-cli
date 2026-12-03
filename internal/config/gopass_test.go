package config

import (
	"errors"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// stubRunGopass replaces runGopass for the duration of the test and restores
// the original afterwards.
func stubRunGopass(t *testing.T, fn func(args []string) (string, error)) {
	t.Helper()
	orig := runGopass
	runGopass = fn
	t.Cleanup(func() { runGopass = orig })
}

func TestResolveFileTokenPassthrough(t *testing.T) {
	stubRunGopass(t, func(args []string) (string, error) {
		t.Fatal("runGopass must not be called for plain token values")
		return "", nil
	})

	got, err := resolveFileToken("plain-token-123")
	if err != nil {
		t.Fatalf("resolveFileToken() error = %v", err)
	}
	if got != "plain-token-123" {
		t.Errorf("resolveFileToken() = %v, want plain-token-123", got)
	}
}

func TestResolveFileTokenDirective(t *testing.T) {
	var gotArgs []string
	stubRunGopass(t, func(args []string) (string, error) {
		gotArgs = args
		return "secret-from-gopass\n", nil
	})

	got, err := resolveFileToken("!gopass show -o gruppe/eintrag")
	if err != nil {
		t.Fatalf("resolveFileToken() error = %v", err)
	}
	if got != "secret-from-gopass" {
		t.Errorf("resolveFileToken() = %q, want trimmed secret", got)
	}
	if len(gotArgs) != 3 || gotArgs[0] != "show" || gotArgs[1] != "-o" || gotArgs[2] != "gruppe/eintrag" {
		t.Errorf("runGopass args = %v, want [show -o gruppe/eintrag]", gotArgs)
	}
}

func TestResolveFileTokenDirectiveMissingArgs(t *testing.T) {
	stubRunGopass(t, func(args []string) (string, error) {
		t.Fatal("runGopass must not be called when the directive has no arguments")
		return "", nil
	})

	_, err := resolveFileToken("!gopass ")
	if err == nil {
		t.Fatal("resolveFileToken() should fail when the directive has no arguments")
	}
	if !strings.Contains(err.Error(), "missing arguments") {
		t.Errorf("error = %v, want mention of missing arguments", err)
	}
}

func TestResolveFileTokenDirectiveGopassFails(t *testing.T) {
	stubRunGopass(t, func(args []string) (string, error) {
		return "", errors.New("exit status 1: entry not found")
	})

	_, err := resolveFileToken("!gopass show -o gruppe/eintrag")
	if err == nil {
		t.Fatal("resolveFileToken() should propagate gopass failures")
	}
	if !strings.Contains(err.Error(), "executing gopass") {
		t.Errorf("error = %v, want gopass execution context", err)
	}
	if strings.Contains(err.Error(), "secret-from") {
		t.Errorf("error = %v, must never contain the resolved secret", err)
	}
}

func TestResolveFileTokenDirectiveEmptySecret(t *testing.T) {
	stubRunGopass(t, func(args []string) (string, error) {
		return "", nil
	})

	_, err := resolveFileToken("!gopass show -o gruppe/eintrag")
	if err == nil {
		t.Fatal("resolveFileToken() should fail on an empty secret")
	}
	if !strings.Contains(err.Error(), "empty secret") {
		t.Errorf("error = %v, want mention of empty secret", err)
	}
}

func TestNormalizeGopassTags(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		wantToken string
	}{
		{
			name:      "unquoted yaml tag form",
			content:   "url: https://git.example.com\ntoken: !gopass show -o gruppe/eintrag\n",
			wantToken: "!gopass show -o gruppe/eintrag",
		},
		{
			name:      "quoted string form",
			content:   "url: https://git.example.com\ntoken: \"!gopass show -o gruppe/eintrag\"\n",
			wantToken: "!gopass show -o gruppe/eintrag",
		},
		{
			name:      "plain token untouched",
			content:   "url: https://git.example.com\ntoken: plain-token\n",
			wantToken: "plain-token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var doc yaml.Node
			if err := yaml.Unmarshal([]byte(tt.content), &doc); err != nil {
				t.Fatalf("yaml.Unmarshal() error = %v", err)
			}
			normalizeGopassTags(&doc)

			var cfg fileConfig
			if err := doc.Decode(&cfg); err != nil {
				t.Fatalf("doc.Decode() error = %v", err)
			}
			if cfg.Token != tt.wantToken {
				t.Errorf("token = %q, want %q", cfg.Token, tt.wantToken)
			}
		})
	}
}
