package output_test

import (
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/config"
	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// These tests live in package output_test (not package output) because they use
// the generated MockConfigService from internal/mocks, and internal/mocks already
// imports internal/output (for MockOutputService) — importing mocks from
// package output would form a cycle. output_test -> mocks -> output is a chain.

func TestProvideServiceHonorsConfigFormat(t *testing.T) {
	// When a ConfigService is registered, ProvideService seeds the default format
	// from GetOutputFormat() via resolveFormat (ADR 0008).
	tests := []struct{ cfgFormat, want string }{
		{"table", "table"},
		{"json", "json"},
		{"", "json"},      // empty -> resolveFormat default JSON
		{"bogus", "json"}, // invalid -> JSON
	}
	for _, tt := range tests {
		ctrl := gomock.NewController(t)
		mockCfg := mocks.NewMockConfigService(ctrl)
		mockCfg.EXPECT().GetOutputFormat().Return(tt.cfgFormat).AnyTimes()
		inj := do.New()
		do.ProvideValue(inj, config.ConfigService(mockCfg))
		do.Provide(inj, output.ProvideService)
		svc, err := do.Invoke[output.OutputService](inj)
		assert.NoError(t, err)
		assert.Equal(t, output.Format(tt.want), svc.GetFormat(), "cfgFormat=%q", tt.cfgFormat)
	}
}

func TestProvideServiceFallsBackToJSON(t *testing.T) {
	// No ConfigService registered -> ProvideService falls back to JSON (the format
	// default is optional; creds services stay strict) — ADR 0008.
	inj := do.New()
	do.Provide(inj, output.ProvideService)
	svc, err := do.Invoke[output.OutputService](inj)
	assert.NoError(t, err)
	assert.Equal(t, output.FormatJSON, svc.GetFormat())
}
