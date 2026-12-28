package sort

import (
	"context"
	"fmt"
	"math"
	"sort"

	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

func init() {
	MustRegisterSorter(context.Background(), "placetype", NewPlacetypeSorter)
}

// byPlacetype implements sort.Interface to order results by placetype.
type byPlacetype []spr.StandardPlacesResult

// Len returns the number of results.
func (s byPlacetype) Len() int {
	return len(s)
}

// Swap swaps the results at indices i and j.
func (s byPlacetype) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

// Less reports whether the result at index i sorts before the result at index j, comparing placetype ranks
// and then placetype names.
func (s byPlacetype) Less(i, j int) bool {

	i_name := s[i].Placetype()
	j_name := s[j].Placetype()

	i_rank := placetypeRank(i_name)
	j_rank := placetypeRank(j_name)

	if i_rank != j_rank {
		return i_rank < j_rank
	}

	// Keep results with the same placetype adjacent
	return i_name < j_name
}

// placetypeRank returns the number of ancestors of a placetype, which is always greater for a
// descendant than for any of its ancestors. Unknown placetypes rank last.
func placetypeRank(name string) int {

	pt, err := placetypes.GetPlacetypeByName(name)

	if err != nil {
		return math.MaxInt
	}

	roles := placetypes.AllRoles()
	ancestors := placetypes.AncestorsForRoles(pt, roles)

	return len(ancestors)
}

// PlacetypeSorter implements the `Sorter` interface to sort results by placetype, ordering an ancestor placetype before its descendants.
type PlacetypeSorter struct {
	// Sorter is embedded to declare the interface; it is left nil.
	Sorter
}

// NewPlacetypeSorter returns a new `PlacetypeSorter`. 'uri' is ignored.
func NewPlacetypeSorter(ctx context.Context, uri string) (Sorter, error) {
	s := &PlacetypeSorter{}
	return s, nil
}

// Sort sorts 'results' by placetype and, if 'follow_on_sorters' are given, sorts results with the same placetype using them.
// The slice returned by 'results' is sorted in place.
func (s *PlacetypeSorter) Sort(ctx context.Context, results spr.StandardPlacesResults, follow_on_sorters ...Sorter) (spr.StandardPlacesResults, error) {

	to_sort := results.Results()
	sort.Stable(byPlacetype(to_sort))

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
