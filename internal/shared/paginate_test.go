//nolint:revive // shared is a common convention for utility packages
package shared

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPaginateAll_SinglePage(t *testing.T) {
	callCount := 0
	fetch := func(page, pageSize int) ([]int, error) {
		callCount++
		assert.Equal(t, 1, page)
		assert.Equal(t, 10, pageSize)
		return []int{1, 2, 3}, nil
	}

	result, err := PaginateAll(fetch, 10)
	assert.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3}, result)
	assert.Equal(t, 1, callCount)
}

func TestPaginateAll_MultiplePages(t *testing.T) {
	pages := [][]int{
		{1, 2, 3, 4, 5},
		{6, 7, 8, 9, 10},
		{11},
	}
	callCount := 0
	fetch := func(page, _ int) ([]int, error) {
		callCount++
		if page > len(pages) {
			return []int{}, nil
		}
		return pages[page-1], nil
	}

	result, err := PaginateAll(fetch, 5)
	assert.NoError(t, err)
	assert.Equal(t, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, result)
	assert.Equal(t, 3, callCount)
}

func TestPaginateAll_EmptyResult(t *testing.T) {
	fetch := func(_, _ int) ([]int, error) {
		return []int{}, nil
	}

	result, err := PaginateAll(fetch, 10)
	assert.NoError(t, err)
	assert.Empty(t, result)
}

func TestPaginateAll_Error(t *testing.T) {
	testErr := errors.New("API error")
	fetch := func(_, _ int) ([]int, error) {
		return nil, testErr
	}

	result, err := PaginateAll(fetch, 10)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, testErr, err)
}
