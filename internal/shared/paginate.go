package shared

// PaginateAll fetches all pages of results using the provided fetch function.
// The fetch function receives page number (1-based) and page size.
// Returns all results concatenated.
func PaginateAll[T any](fetch func(page, pageSize int) ([]T, error), pageSize int) ([]T, error) {
	var all []T
	page := 1
	for {
		results, err := fetch(page, pageSize)
		if err != nil {
			return nil, err
		}
		if len(results) == 0 {
			break
		}
		all = append(all, results...)
		if len(results) < pageSize {
			break
		}
		page++
	}
	return all, nil
}
