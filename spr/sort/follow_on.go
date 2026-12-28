package sort

import (
	"context"
	"fmt"

	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// ApplyFollowOnSortersKeyFunc returns the grouping key for a result, used to decide which results are sorted together by the follow-on sorters.
type ApplyFollowOnSortersKeyFunc func(context.Context, spr.StandardPlacesResult) (string, error)

// ApplyFollowOnSorters groups consecutive 'results' with the same 'key_func' key and sorts each group using the first of
// 'follow_on_sorters' (passing the remaining sorters along to it), returning the concatenated results. 'results' should
// already be ordered so that results sharing a key are adjacent, and at least one sorter must be provided.
// It returns an error if no sorter is provided or if 'key_func' or a sorter fails.
func ApplyFollowOnSorters(ctx context.Context, results []spr.StandardPlacesResult, key_func ApplyFollowOnSortersKeyFunc, follow_on_sorters ...Sorter) ([]spr.StandardPlacesResult, error) {

	if len(follow_on_sorters) == 0 {
		return nil, fmt.Errorf("At least one follow-on sorter is required")
	}

	next_sorter := follow_on_sorters[0]
	other_sorters := follow_on_sorters[1:]

	final := make([]spr.StandardPlacesResult, 0, len(results))
	group := make([]spr.StandardPlacesResult, 0)

	last_key := ""

	doNextSort := func() error {

		if len(group) == 0 {
			return nil
		}

		sorted, err := next_sorter.Sort(ctx, NewSortedStandardPlacesResults(group), other_sorters...)

		if err != nil {
			return fmt.Errorf("Failed to apply next sorter to '%s', %w", last_key, err)
		}

		final = append(final, sorted.Results()...)
		group = make([]spr.StandardPlacesResult, 0)
		return nil
	}

	for _, s := range results {

		key, err := key_func(ctx, s)

		if err != nil {
			return nil, fmt.Errorf("Failed to derive key from key func, %w", err)
		}

		if key != last_key {

			err := doNextSort()

			if err != nil {
				return nil, err
			}

			last_key = key
		}

		group = append(group, s)
	}

	err := doNextSort()

	if err != nil {
		return nil, err
	}

	return final, nil
}
