package output

import (
	"bytes"
	"os"
	"testing"

	"codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v2/models"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintActionRunners(t *testing.T) {
	tests := []struct {
		name    string
		runners []*models.ActionRunner
		format  Format
		wantErr bool
	}{
		{
			name: "list of runners",
			runners: []*models.ActionRunner{
				{ID: 1, Name: "runner-1", Status: "active"},
				{ID: 2, Name: "runner-2", Status: "offline"},
			},
			format: FormatJSON,
		},
		{
			name:    "empty list",
			runners: []*models.ActionRunner{},
			format:  FormatJSON,
		},
		{
			name:    "nil runner in list",
			runners: []*models.ActionRunner{{ID: 1}, nil, {ID: 2}},
			format:  FormatJSON,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintActionRunners(tt.runners)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			_ = r
		})
	}
}

func TestPrintActionRunnerView(t *testing.T) {
	tests := []struct {
		name    string
		runner  shared.ActionRunnerViewResponse
		format  Format
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name: "full runner view",
			runner: shared.ActionRunnerViewResponse{
				ID:          123,
				Name:        "prod-runner",
				Status:      "active",
				Labels:      []string{"linux", "amd64"},
				Version:     "v2.300.0",
				Description: "Production runner",
				UUID:        "abc-123-def",
				Ephemeral:   false,
			},
			format: FormatJSON,
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, `"id": 123`)
				assert.Contains(t, out, `"name": "prod-runner"`)
			},
		},
		{
			name: "ephemeral runner",
			runner: shared.ActionRunnerViewResponse{
				ID:        456,
				Name:      "ephemeral-1",
				Status:    "active",
				Labels:    []string{"linux"},
				Ephemeral: true,
			},
			format: FormatJSON,
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, `"ephemeral": true`)
			},
		},
		{
			name: "minimal runner",
			runner: shared.ActionRunnerViewResponse{
				ID:     789,
				Name:   "basic",
				Status: "idle",
			},
			format: FormatJSON,
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, `"id": 789`)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintActionRunnerView(tt.runner)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			var buf bytes.Buffer
			buf.ReadFrom(r)
			out := buf.String()

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}

func TestPrintRegistrationToken(t *testing.T) {
	tests := []struct {
		name    string
		token   *models.RegistrationToken
		format  Format
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name: "plain format shows raw token",
			token: &models.RegistrationToken{
				Token: "ghp_1234567890abcdef",
			},
			format: FormatPlain,
			check: func(t *testing.T, out string) {
				assert.Equal(t, "ghp_1234567890abcdef\n", out)
			},
		},
		{
			name:   "nil token in plain format",
			token:  nil,
			format: FormatPlain,
			check: func(t *testing.T, out string) {
				assert.Empty(t, out)
			},
		},
		{
			name: "json format shows full token object",
			token: &models.RegistrationToken{
				Token: "ghp_ABCDEF",
			},
			format: FormatJSON,
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, `"token":`)
				assert.Contains(t, out, "ghp_ABCDEF")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{format: tt.format}
			err := p.PrintRegistrationToken(tt.token)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			var buf bytes.Buffer
			buf.ReadFrom(r)
			out := buf.String()

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}

func TestFormatActionRunnerLine(t *testing.T) {
	tests := []struct {
		name   string
		runner shared.ActionRunnerListItem
		fields []string
		want   string
	}{
		{
			name: "default format",
			runner: shared.ActionRunnerListItem{
				ID:      1,
				Name:    "runner-1",
				Status:  "active",
				Labels:  []string{"linux", "amd64"},
				Version: "v2.300.0",
			},
			fields: nil,
			want:   "1 runner-1 active [linux,amd64] v2.300.0",
		},
		{
			name: "minimal runner",
			runner: shared.ActionRunnerListItem{
				ID:     2,
				Name:   "runner-2",
				Status: "offline",
				Labels: []string{},
			},
			fields: nil,
			want:   "2 runner-2 offline",
		},
		{
			name: "with fields - id and status",
			runner: shared.ActionRunnerListItem{
				ID:      100,
				Name:    "prod",
				Status:  "active",
				Labels:  []string{"linux"},
				Version: "v2.0.0",
			},
			fields: []string{"id", "status"},
			want:   "100 active",
		},
		{
			name: "with fields - name and labels",
			runner: shared.ActionRunnerListItem{
				ID:      200,
				Name:    "dev-runner",
				Status:  "idle",
				Labels:  []string{"windows", "arm64"},
				Version: "v3.0.0",
			},
			fields: []string{"name", "labels"},
			want:   "dev-runner windows,arm64",
		},
		{
			name: "with fields - empty labels",
			runner: shared.ActionRunnerListItem{
				ID:      300,
				Name:    "test-runner",
				Status:  "active",
				Labels:  []string{},
				Version: "v1.5.0",
			},
			fields: []string{"id", "name", "labels", "version"},
			want:   "300 test-runner v1.5.0",
		},
		{
			name: "with fields - version when empty",
			runner: shared.ActionRunnerListItem{
				ID:      400,
				Name:    "basic-runner",
				Status:  "active",
				Labels:  []string{"linux"},
				Version: "",
			},
			fields: []string{"id", "name", "version"},
			want:   "400 basic-runner",
		},
		{
			name: "single label",
			runner: shared.ActionRunnerListItem{
				ID:      500,
				Name:    "single",
				Status:  "active",
				Labels:  []string{"self-hosted"},
				Version: "v2.0.0",
			},
			fields: nil,
			want:   "500 single active [self-hosted] v2.0.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &outputImpl{}
			got := p.formatActionRunnerLine(tt.runner, tt.fields)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPrintActionRunnersTable(t *testing.T) {
	tests := []struct {
		name    string
		items   []shared.ActionRunnerListItem
		wantErr bool
	}{
		{
			name: "multiple runners",
			items: []shared.ActionRunnerListItem{
				{ID: 1, Name: "runner-1", Status: "active", Labels: []string{"linux"}, Version: "v2.0"},
				{ID: 2, Name: "runner-2", Status: "offline", Labels: []string{"windows"}, Version: "v3.0"},
			},
		},
		{
			name:  "empty list",
			items: []shared.ActionRunnerListItem{},
		},
		{
			name: "single runner",
			items: []shared.ActionRunnerListItem{
				{ID: 123, Name: "prod", Status: "active", Labels: []string{"amd64"}, Version: "v2.300.0"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.printActionRunnersTable(tt.items)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			_ = r
		})
	}
}

func TestPrintActionRunnersPlain(t *testing.T) {
	tests := []struct {
		name    string
		items   []shared.ActionRunnerListItem
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name: "multiple runners",
			items: []shared.ActionRunnerListItem{
				{ID: 1, Name: "runner-1", Status: "active", Labels: []string{"linux"}, Version: "v2.0"},
				{ID: 2, Name: "runner-2", Status: "offline", Labels: []string{"windows"}, Version: "v3.0"},
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "1 runner-1 active")
				assert.Contains(t, out, "2 runner-2 offline")
			},
		},
		{
			name:  "empty list",
			items: []shared.ActionRunnerListItem{},
			check: func(t *testing.T, out string) {
				assert.Empty(t, out)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.printActionRunnersPlain(tt.items)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			var buf bytes.Buffer
			buf.ReadFrom(r)
			out := buf.String()

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}

func TestPrintActionRunnerViewTable(t *testing.T) {
	tests := []struct {
		name    string
		runner  shared.ActionRunnerViewResponse
		wantErr bool
	}{
		{
			name: "full runner view",
			runner: shared.ActionRunnerViewResponse{
				ID:          123,
				Name:        "prod-runner",
				Status:      "active",
				Labels:      []string{"linux", "amd64"},
				Version:     "v2.300.0",
				Description: "Production runner",
				UUID:        "abc-123-def",
				Ephemeral:   false,
			},
		},
		{
			name: "minimal runner view",
			runner: shared.ActionRunnerViewResponse{
				ID:     456,
				Name:   "basic",
				Status: "idle",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.printActionRunnerViewTable(tt.runner)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			_ = r
		})
	}
}

func TestPrintActionRunnerViewPlain(t *testing.T) {
	tests := []struct {
		name    string
		runner  shared.ActionRunnerViewResponse
		wantErr bool
		check   func(t *testing.T, out string)
	}{
		{
			name: "full runner view",
			runner: shared.ActionRunnerViewResponse{
				ID:          123,
				Name:        "prod-runner",
				Status:      "active",
				Labels:      []string{"linux", "amd64"},
				Version:     "v2.300.0",
				Description: "Production runner",
				UUID:        "abc-123-def",
				Ephemeral:   false,
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "#123 prod-runner [active]")
				assert.Contains(t, out, "Labels: linux,amd64")
				assert.Contains(t, out, "Version: v2.300.0")
				assert.Contains(t, out, "Description: Production runner")
			},
		},
		{
			name: "ephemeral runner",
			runner: shared.ActionRunnerViewResponse{
				ID:        456,
				Name:      "ephemeral-1",
				Status:    "active",
				Labels:    []string{"linux"},
				Ephemeral: true,
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "#456 ephemeral-1 [active]")
			},
		},
		{
			name: "minimal runner",
			runner: shared.ActionRunnerViewResponse{
				ID:     789,
				Name:   "basic",
				Status: "idle",
			},
			check: func(t *testing.T, out string) {
				assert.Contains(t, out, "#789 basic [idle]")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			p := &outputImpl{}
			err := p.printActionRunnerViewPlain(tt.runner)

			w.Close()
			os.Stdout = old

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			var buf bytes.Buffer
			buf.ReadFrom(r)
			out := buf.String()

			if tt.check != nil {
				tt.check(t, out)
			}
		})
	}
}
