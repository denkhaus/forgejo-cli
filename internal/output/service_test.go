package output

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
)

func TestProvideService(t *testing.T) {
	svc, err := ProvideService(nil)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

	// Verify interface compliance
	var _ OutputService = svc //nolint:staticcheck
}

func TestOutputServicePrint(t *testing.T) {
	svc, err := ProvideService(nil)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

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
}

func TestOutputServicePrintError(t *testing.T) {
	svc, err := ProvideService(nil)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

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
}

func TestOutputServicePrintSuccess(t *testing.T) {
	svc, err := ProvideService(nil)
	if err != nil {
		t.Fatalf("ProvideService() error = %v", err)
	}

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
}

func TestFormatConstants(t *testing.T) {
	assert.Equal(t, Format("json"), FormatJSON)
	assert.Equal(t, Format("table"), FormatTable)
	assert.Equal(t, Format("plain"), FormatPlain)
}

func TestService_SetFormat_GetFormat(t *testing.T) {
	svc, _ := ProvideService(nil)
	assert.Equal(t, FormatJSON, svc.GetFormat())

	svc.SetFormat(FormatTable)
	assert.Equal(t, FormatTable, svc.GetFormat())

	svc.SetFormat(FormatPlain)
	assert.Equal(t, FormatPlain, svc.GetFormat())
}

func TestPrintIssuesPlainWithFields(t *testing.T) {
	tests := []struct {
		name           string
		fields         []string
		expectedOutput string
	}{
		{
			name:           "labels field displayed",
			fields:         []string{"num", "title", "labels"},
			expectedOutput: "1 Test Issue [bug,feature]",
		},
		{
			name:           "labels field with other fields",
			fields:         []string{"num", "title", "state", "labels"},
			expectedOutput: "1 Test Issue (open) [bug,feature]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := ProvideService(nil)
			svc.SetFormat(FormatPlain)
			svc.SetFields(tt.fields)

			// Capture stdout
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			issues := []shared.IssueListItem{
				{Num: 1, Title: "Test Issue", State: "open", Labels: []string{"bug", "feature"}},
			}

			err := svc.PrintIssuesWithFields(issues, tt.fields)

			_ = w.Close()
			os.Stdout = old

			assert.NoError(t, err)

			var buf bytes.Buffer
			_, _ = buf.ReadFrom(r)
			output := buf.String()

			assert.Contains(t, output, tt.expectedOutput)
		})
	}
}
