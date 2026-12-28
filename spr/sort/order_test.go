package sort

import (
	"context"
	"slices"
	"testing"

	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

type namedResult struct {
	spr.StandardPlacesResult
	name      string
	placetype string
}

func (r namedResult) Name() string {
	return r.name
}

func (r namedResult) Placetype() string {
	return r.placetype
}

func TestFollowOnGroups(t *testing.T) {

	ctx := t.Context()

	nm_sorter, err := NewNameSorter(ctx, "name://")

	if err != nil {
		t.Fatal(err)
	}

	// Empty keys and keys which are not adjacent
	input := []spr.StandardPlacesResult{
		namedResult{name: "c", placetype: ""},
		namedResult{name: "b", placetype: "x"},
		namedResult{name: "a", placetype: ""},
	}

	key_func := func(ctx context.Context, s spr.StandardPlacesResult) (string, error) {
		return s.Placetype(), nil
	}

	sorted, err := ApplyFollowOnSorters(ctx, input, key_func, nm_sorter)

	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, len(sorted))

	for i, r := range sorted {
		names[i] = r.Name()
	}

	if !slices.Equal(names, []string{"c", "b", "a"}) {
		t.Fatalf("Unexpected results: %v", names)
	}
}

func TestPlacetypeOrder(t *testing.T) {

	ctx := t.Context()

	pt_sorter, err := NewPlacetypeSorter(ctx, "placetype://")

	if err != nil {
		t.Fatal(err)
	}

	// Venue, address and unknown placetypes mixed with ancestors which are not adjacent in the input
	input := []spr.StandardPlacesResult{
		namedResult{placetype: "bogus"},
		namedResult{placetype: "venue"},
		namedResult{placetype: "locality"},
		namedResult{placetype: "timezone"},
		namedResult{placetype: "country"},
		namedResult{placetype: "neighbourhood"},
		namedResult{placetype: "region"},
	}

	sorted, err := pt_sorter.Sort(ctx, NewSortedStandardPlacesResults(input))

	if err != nil {
		t.Fatal(err)
	}

	index := make(map[string]int)

	for i, r := range sorted.Results() {
		index[r.Placetype()] = i
	}

	order := []string{"country", "region", "locality", "neighbourhood", "venue", "bogus"}

	for i := 1; i < len(order); i++ {

		if index[order[i-1]] > index[order[i]] {
			t.Fatalf("Expected %s before %s, %v", order[i-1], order[i], index)
		}
	}
}
