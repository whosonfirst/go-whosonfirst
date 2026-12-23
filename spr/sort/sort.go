package sort

import (
	"context"

	"github.com/aaronland/go-roster/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// SortedStandardPlacesResults implements the `spr.StandardPlacesResults` interface for sorted results.
type SortedStandardPlacesResults struct {
	// StandardPlacesResults is embedded to declare the interface; it is left nil.
	spr.StandardPlacesResults `json:"-"`
	// Places is the sorted list of results.
	Places []spr.StandardPlacesResult `json:"places"`
}

// Results returns a list of `spr.StandardPlacesResult` instances.
func (r *SortedStandardPlacesResults) Results() []spr.StandardPlacesResult {
	return r.Places
}

// NewSortedStandardPlacesResults returns a `spr.StandardPlacesResults` instance wrapping 'places'.
func NewSortedStandardPlacesResults(places []spr.StandardPlacesResult) spr.StandardPlacesResults {
	return &SortedStandardPlacesResults{
		Places: places,
	}
}

// Sorter provides an interface for sorting `spr.StandardPlacesResults` instances
type Sorter interface {
	// Sort sorts a `spr.StandardPlacesResults` instance according to rules defined by the interface implementation.
	Sort(context.Context, spr.StandardPlacesResults, ...Sorter) (spr.StandardPlacesResults, error)
}

// registry maps URI schemes to Sorter initialization functions.
var registry = roster.NewRegistry[Sorter]()

// SorterInitializationFunc is a function used to create a Sorter from a URI.
type SorterInitializationFunc = roster.Factory[Sorter]

// MustRegisterSorter is like RegisterSorter but panics if registration fails.
func MustRegisterSorter(ctx context.Context, scheme string, fn SorterInitializationFunc) {

	err := RegisterSorter(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterSorter registers 'fn' as the function used to create Sorter instances for 'scheme'.
func RegisterSorter(ctx context.Context, scheme string, fn SorterInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewSorter returns a new Sorter for 'uri', using the initialization function registered for its scheme.
func NewSorter(ctx context.Context, uri string) (Sorter, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered sorter schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
