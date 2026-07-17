package release

import (
	"testing"

	"github.com/denkhaus/forgejo-cli/internal/mocks"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
	"go.uber.org/mock/gomock"
)

func TestDefaultRelease(t *testing.T) {
	t.Run("creates valid release fixture", func(t *testing.T) {
		release := defaultRelease(1, "v1.0.0")
		require.Equal(t, int64(1), release.ID)
		require.Equal(t, "v1.0.0", release.TagName)
		require.NotNil(t, release.Author)
	})
}

// Test shared parsing functions used in the package
func TestSharedParseIndexUsed(t *testing.T) {
	t.Run("ParseIndex handles valid numbers", func(t *testing.T) {
		id, err := shared.ParseIndex("42")
		require.NoError(t, err)
		require.Equal(t, int64(42), id)
	})

	t.Run("ParseIndex rejects invalid input", func(t *testing.T) {
		_, err := shared.ParseIndex("not-a-number")
		require.Error(t, err)
	})
}

func TestApplyOutput(t *testing.T) {
	tests := []struct {
		name      string
		outputVal string
		fieldsVal string
		colorVal  string
		setupMock func(*mocks.MockOutputService)
		skipColor bool // skip SetColorMode expectation
	}{
		{
			name:      "sets format and fields",
			outputVal: "json",
			fieldsVal: "id,title",
			setupMock: func(m *mocks.MockOutputService) {
				m.EXPECT().SetFormat(output.Format("json"))
				m.EXPECT().SetFields([]string{"id", "title"})
			},
			skipColor: true,
		},
		{
			name:      "sets only format with empty fields",
			outputVal: "table",
			fieldsVal: "",
			setupMock: func(m *mocks.MockOutputService) {
				m.EXPECT().SetFormat(output.Format("table"))
				m.EXPECT().SetFields(gomock.Any()).Do(func(f []string) {
					// Verify it's an empty or nil slice
					require.Empty(t, f)
				})
			},
			skipColor: true,
		},
		{
			name:      "parses comma-separated fields",
			outputVal: "json",
			fieldsVal: "id,title,state,author",
			setupMock: func(m *mocks.MockOutputService) {
				m.EXPECT().SetFormat(output.Format("json"))
				m.EXPECT().SetFields([]string{"id", "title", "state", "author"})
			},
			skipColor: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockOutput := mocks.NewMockOutputService(ctrl)
			tt.setupMock(mockOutput)

			// Create a command with the flags we need
			cmd := &cli.Command{
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "output", Value: tt.outputVal},
					&cli.StringFlag{Name: "fields", Value: tt.fieldsVal},
					&cli.StringFlag{Name: "color", Value: tt.colorVal},
				},
			}

			applyOutput(cmd, mockOutput)
		})
	}
}

// Benchmark for defaultRelease
func BenchmarkDefaultRelease(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = defaultRelease(int64(i), "v1.0.0")
	}
}
