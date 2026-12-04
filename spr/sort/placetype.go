package sort

import (
	"context"
	"fmt"
	"sort"

	"github.com/whosonfirst/go-whosonfirst/v4/placetypes"
	"github.com/whosonfirst/go-whosonfirst/v4/spr"
)

func init() {
	MustRegisterSorter(context.Background(), "placetype", NewPlacetypeSorter)
}

type byPlacetype []spr.StandardPlacesResult

func (s byPlacetype) Len() int {
	return len(s)
}

func (s byPlacetype) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

func (s byPlacetype) Less(i, j int) bool {

	i_pt, err := placetypes.GetPlacetypeByName(s[i].Placetype())

	if err != nil {
		return false
	}

	j_pt, err := placetypes.GetPlacetypeByName(s[j].Placetype())

	if err != nil {
		return false
	}

	return placetypes.IsDescendant(i_pt, j_pt)
}

// PlacetypeSorter implements the `Sorter` interface to sort results by placetype, ordering a descendant placetype before its ancestors.
type PlacetypeSorter struct {
	Sorter
}

// NewPlacetypeSorter returns a new `PlacetypeSorter`. 'uri' is ignored.
func NewPlacetypeSorter(ctx context.Context, uri string) (Sorter, error) {
	s := &PlacetypeSorter{}
	return s, nil
}

// Sort sorts 'results' by placetype and, if 'follow_on_sorters' are given, sorts results with the same placetype using them.
func (s *PlacetypeSorter) Sort(ctx context.Context, results spr.StandardPlacesResults, follow_on_sorters ...Sorter) (spr.StandardPlacesResults, error) {

	to_sort := results.Results()
	sort.Sort(byPlacetype(to_sort))

	switch len(follow_on_sorters) {
	case 0:

		return NewSortedStandardPlacesResults(to_sort), nil

	default:

		key_func := func(ctx context.Context, s spr.StandardPlacesResult) (string, error) {
			return s.Placetype(), nil
		}

		final, err := ApplyFollowOnSorters(ctx, to_sort, key_func, follow_on_sorters...)

		if err != nil {
			return nil, fmt.Errorf("Failed to apply follow on sorters, %w", err)
		}

		return NewSortedStandardPlacesResults(final), nil
	}
}
