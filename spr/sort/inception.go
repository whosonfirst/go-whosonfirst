package sort

import (
	"context"
	"fmt"
	"sort"

	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

func init() {
	MustRegisterSorter(context.Background(), "inception", NewInceptionSorter)
}

// byInception implements sort.Interface to order results by inception date.
type byInception []spr.StandardPlacesResult

// Len returns the number of results.
func (s byInception) Len() int {
	return len(s)
}

// Swap swaps the results at indices i and j.
func (s byInception) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

// Less reports whether the result at index i has an inception date before that of the result at index j.
// Results lacking an inception date sort last.
func (s byInception) Less(i, j int) bool {

	i_inception := s[i].Inception()
	j_inception := s[j].Inception()

	// Inception is nil for alt records and unparseable dates

	if i_inception == nil || i_inception.String() == "" {
		return false
	}

	if j_inception == nil || j_inception.String() == "" {
		return true
	}

	is_before, err := i_inception.Before(j_inception)

	if err != nil {
		return false
	}

	return is_before
}

// InceptionSorter implements the `Sorter` interface to sort results by inception date, earliest first, with results lacking an inception date last.
type InceptionSorter struct {
	// Sorter is embedded to declare the interface; it is left nil.
	Sorter
}

// NewInceptionSorter returns a new `InceptionSorter`. 'uri' is ignored.
func NewInceptionSorter(ctx context.Context, uri string) (Sorter, error) {
	s := &InceptionSorter{}
	return s, nil
}

// Sort sorts 'results' by inception date and, if 'follow_on_sorters' are given, sorts results with the same inception value using them.
// The slice returned by 'results' is sorted in place.
func (s *InceptionSorter) Sort(ctx context.Context, results spr.StandardPlacesResults, follow_on_sorters ...Sorter) (spr.StandardPlacesResults, error) {

	to_sort := results.Results()
	sort.Sort(byInception(to_sort))

	switch len(follow_on_sorters) {
	case 0:

		return NewSortedStandardPlacesResults(to_sort), nil

	default:

		// TBD apply a formatting or degree-of-granularity rule to s.Inception() ?

		key_func := func(ctx context.Context, s spr.StandardPlacesResult) (string, error) {

			d := s.Inception()

			if d == nil {
				return "", nil
			}

			return d.String(), nil
		}

		final, err := ApplyFollowOnSorters(ctx, to_sort, key_func, follow_on_sorters...)

		if err != nil {
			return nil, fmt.Errorf("Failed to apply follow on sorters, %w", err)
		}

		return NewSortedStandardPlacesResults(final), nil
	}
}
