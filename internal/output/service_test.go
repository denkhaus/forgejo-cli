package output

import (
	"bytes"
	"encoding/json"
	"os"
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
	tests := []struct {
		name     string
		jsonMode bool
		wantJSON bool
	}{
		{
			name:     "text mode by default",
			wantJSON: false,
		},
		{
			name:     "json mode enabled",
			jsonMode: true,
			wantJSON: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			injector := do.New()

			// Provide config service
			do.Provide(injector, config.ProvideService)

			svc, err := ProvideService(injector)
			if err != nil {
				t.Fatalf("ProvideService() error = %v", err)
			}

			// Verify interface compliance
			var _ = svc

			// Test SetJSONMode
			if tt.jsonMode {
				svc.SetJSONMode(true)
			}

			if got := svc.IsJSONMode(); got != tt.wantJSON {
				t.Errorf("IsJSONMode() = %v, want %v", got, tt.wantJSON)
			}
		})
	}
}

func TestOutputServicePrint(t *testing.T) {
	setupTestConfig(t)
	injector := do.New()
	do.Provide(injector, config.ProvideService)

	svc, err := ProvideService(injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

	t.Run("text mode", func(t *testing.T) {
		svc.SetJSONMode(false)
		// Print should work without error in Text mode
		if err := svc.Print("test message"); err != nil {
			t.Errorf("Print() error = %v", err)
		}
	})

	t.Run("json mode", func(t *testing.T) {
		svc.SetJSONMode(true)
		// Capture stdout
		old := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		data := map[string]string{"key": "value"}
		if err := svc.Print(data); err != nil {
			t.Errorf("Print() error = %v", err)
		}

		_ = w.Close()
		os.Stdout = old

		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r)
		output := buf.String()

		// Verify JSON output
		var result map[string]string
		if err := json.Unmarshal([]byte(output), &result); err != nil {
			t.Errorf("Output is not valid JSON: %v", err)
		}
		if result["key"] != "value" {
			t.Errorf("JSON output = %v, want key=value", result)
		}
	})
}

func TestOutputServicePrintError(t *testing.T) {
	setupTestConfig(t)
	injector := do.New()
	do.Provide(injector, config.ProvideService)

	svc, err := ProvideService(injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

	t.Run("text mode error", func(t *testing.T) {
		svc.SetJSONMode(false)
		testErr := os.ErrNotExist
		if err := svc.PrintError(testErr); err != nil {
			t.Errorf("PrintError() error = %v", err)
		}
	})

	t.Run("json mode error", func(t *testing.T) {
		svc.SetJSONMode(true)
		testErr := os.ErrNotExist

		// Capture stderr
		old := os.Stderr
		r, w, _ := os.Pipe()
		os.Stderr = w

		if err := svc.PrintError(testErr); err != nil {
			t.Errorf("PrintError() error = %v", err)
		}

		_ = w.Close()
		os.Stderr = old

		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r)
		output := buf.String()

		// Verify JSON error output
		var result map[string]string
		if err := json.Unmarshal([]byte(output), &result); err != nil {
			t.Errorf("Error output is not valid JSON: %v", err)
		}
		if result["error"] == "" {
			t.Errorf("JSON error output should contain 'error' field")
		}
	})
}

func TestOutputServicePrintSuccess(t *testing.T) {
	setupTestConfig(t)
	injector := do.New()
	do.Provide(injector, config.ProvideService)

	svc, err := ProvideService(injector)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

	t.Run("text mode success", func(t *testing.T) {
		svc.SetJSONMode(false)
		if err := svc.PrintSuccess("Operation completed"); err != nil {
			t.Errorf("PrintSuccess() error = %v", err)
		}
	})

	t.Run("json mode success", func(t *testing.T) {
		svc.SetJSONMode(true)

		// Capture stdout
		old := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		if err := svc.PrintSuccess("Operation completed"); err != nil {
			t.Errorf("PrintSuccess() error = %v", err)
		}

		_ = w.Close()
		os.Stdout = old

		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r)
		output := buf.String()

		// Verify JSON success output
		var result map[string]string
		if err := json.Unmarshal([]byte(output), &result); err != nil {
			t.Errorf("Success output is not valid JSON: %v", err)
		}
		if result["status"] != "success" {
			t.Errorf("JSON success output should have status='success'")
		}
		if result["message"] != "Operation completed" {
			t.Errorf("JSON success output message = %v, want 'Operation completed'", result["message"])
		}
	})
}
