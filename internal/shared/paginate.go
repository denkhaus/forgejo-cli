package shared

// DefaultPaginationSize is the per-request page size used when fanning out
// under --all via PaginateAll (independent of the user's --limit).
const DefaultPaginationSize = 50

// PaginateAll fetches all pages of results using the provided fetch function.
// The fetch function receives page number (1-based) and page size. Returns all
// results concatenated.
//
// pageSize is the per-request page size (callers pass a fixed value, typically
// 50) and is independent of the user's --limit. So under --all the user's
// --limit is ignored: every page is fetched at pageSize until an empty/short
// page is returned. See LimitFlag.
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
