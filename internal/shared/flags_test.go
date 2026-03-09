package shared

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAllFlag(t *testing.T) {
	assert.Equal(t, "all", AllFlag.Name)
	assert.Contains(t, AllFlag.Usage, "all results")
}

func TestOutputFlag(t *testing.T) {
	assert.Equal(t, "output", OutputFlag.Name)
	assert.Equal(t, []string{"o"}, OutputFlag.Aliases)
	assert.Equal(t, "json", OutputFlag.Value)
}

func TestFieldsFlag(t *testing.T) {
	assert.Equal(t, "fields", FieldsFlag.Name)
}

func TestSearchFlag(t *testing.T) {
	assert.Equal(t, "search", SearchFlag.Name)
}

func TestAuthorFlag(t *testing.T) {
	assert.Equal(t, "author", AuthorFlag.Name)
}

func TestNoHintsFlag(t *testing.T) {
	assert.Equal(t, "no-hints", NoHintsFlag.Name)
}
