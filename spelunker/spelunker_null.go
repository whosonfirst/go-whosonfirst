package spelunker

import (
	"context"
	"time"

	"github.com/aaronland/go-pagination"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// NullSpelunker implements the [Spelunker] interface but returns an `ErrNotImplemented` error for every method.
// The easiest way to think about NullSpelunker is that it's a template for implementing the Spelunker interface
// for an actual working database.
type NullSpelunker struct {
	// Spelunker is the embedded interface that `NullSpelunker` satisfies; it is not assigned.
	Spelunker
}

func init() {
	ctx := context.Background()
	RegisterSpelunker(ctx, "null", NewNullSpelunker)
}

// NewNullSpelunker returns an implementation of the [Spelunker] interface that returns an `ErrNotImplemented` error
// for every method. 'uri' is expected to take the form of:
//
//	null://
//
// Its value is otherwise ignored.
func NewNullSpelunker(ctx context.Context, uri string) (Spelunker, error) {
	s := &NullSpelunker{}
	return s, nil
}

// GetRecordForId implements [Spelunker.GetRecordForId] and always returns [ErrNotImplemented].
func (s *NullSpelunker) GetRecordForId(ctx context.Context, id int64, uri_args *uri.URIArgs) ([]byte, error) {
	return nil, ErrNotImplemented
}

// GetSPRForId implements [Spelunker.GetSPRForId] and always returns [ErrNotImplemented].
func (s *NullSpelunker) GetSPRForId(ctx context.Context, id int64, uri_args *uri.URIArgs) (spr.StandardPlacesResult, error) {
	return nil, ErrNotImplemented
}

// GetFeatureForId implements [Spelunker.GetFeatureForId] and always returns [ErrNotImplemented].
func (s *NullSpelunker) GetFeatureForId(ctx context.Context, id int64, uri_args *uri.URIArgs) ([]byte, error) {
	return nil, ErrNotImplemented
}

// GetDescendants implements [Spelunker.GetDescendants] and always returns [ErrNotImplemented].
func (s *NullSpelunker) GetDescendants(ctx context.Context, pg_opts pagination.Options, id int64, filters []Filter) (spr.StandardPlacesResults, pagination.Results, error) {
	return nil, nil, ErrNotImplemented
}

// GetDescendantsFaceted implements [Spelunker.GetDescendantsFaceted] and always returns [ErrNotImplemented].
func (s *NullSpelunker) GetDescendantsFaceted(ctx context.Context, id int64, filters []Filter, facets []*Facet) ([]*Faceting, error) {
	return nil, ErrNotImplemented
}

// CountDescendants implements [Spelunker.CountDescendants] and always returns [ErrNotImplemented].
func (s *NullSpelunker) CountDescendants(ctx context.Context, id int64) (int64, error) {
	return 0, ErrNotImplemented
}

// Search implements [Spelunker.Search] and always returns [ErrNotImplemented].
func (s *NullSpelunker) Search(ctx context.Context, pg_opts pagination.Options, q *SearchOptions, filters []Filter) (spr.StandardPlacesResults, pagination.Results, error) {
	return nil, nil, ErrNotImplemented
}

// SearchFaceted implements [Spelunker.SearchFaceted] and always returns [ErrNotImplemented].
func (s *NullSpelunker) SearchFaceted(ctx context.Context, q *SearchOptions, filters []Filter, facets []*Facet) ([]*Faceting, error) {
	return nil, ErrNotImplemented
}

// GetRecent implements [Spelunker.GetRecent] and always returns [ErrNotImplemented].
func (s *NullSpelunker) GetRecent(ctx context.Context, pg_opts pagination.Options, d time.Duration, filters []Filter) (spr.StandardPlacesResults, pagination.Results, error) {
	return nil, nil, ErrNotImplemented
}

// GetRecentFaceted implements [Spelunker.GetRecentFaceted] and always returns [ErrNotImplemented].
func (s *NullSpelunker) GetRecentFaceted(ctx context.Context, d time.Duration, filters []Filter, facets []*Facet) ([]*Faceting, error) {
	return nil, ErrNotImplemented
}

// GetPlacetypes implements [Spelunker.GetPlacetypes] and always returns [ErrNotImplemented].
func (s *NullSpelunker) GetPlacetypes(ctx context.Context) (*Faceting, error) {
	return nil, ErrNotImplemented
}

// HasPlacetype implements [Spelunker.HasPlacetype] and always returns [ErrNotImplemented].
func (s *NullSpelunker) HasPlacetype(ctx context.Context, pg_opts pagination.Options, pt *placetypes.WOFPlacetype, filters []Filter) (spr.StandardPlacesResults, pagination.Results, error) {
	return nil, nil, ErrNotImplemented
}

// HasPlacetypeFaceted implements [Spelunker.HasPlacetypeFaceted] and always returns [ErrNotImplemented].
func (s *NullSpelunker) HasPlacetypeFaceted(ctx context.Context, pt *placetypes.WOFPlacetype, filters []Filter, facets []*Facet) ([]*Faceting, error) {
	return nil, ErrNotImplemented
}

// GetAlternatePlacetypes implements [Spelunker.GetAlternatePlacetypes] and always returns [ErrNotImplemented].
func (s *NullSpelunker) GetAlternatePlacetypes(ctx context.Context) (*Faceting, error) {
	return nil, ErrNotImplemented
}

// HasAlternatePlacetype implements [Spelunker.HasAlternatePlacetype] and always returns [ErrNotImplemented].
func (s *NullSpelunker) HasAlternatePlacetype(ctx context.Context, pg_opts pagination.Options, pt string, filters []Filter) (spr.StandardPlacesResults, pagination.Results, error) {
	return nil, nil, ErrNotImplemented
}

// HasAlternatePlacetypeFaceted implements [Spelunker.HasAlternatePlacetypeFaceted] and always returns [ErrNotImplemented].
func (s *NullSpelunker) HasAlternatePlacetypeFaceted(ctx context.Context, pt string, filters []Filter, facets []*Facet) ([]*Faceting, error) {
	return nil, ErrNotImplemented
}

// GetConcordances implements [Spelunker.GetConcordances] and always returns [ErrNotImplemented].
func (s *NullSpelunker) GetConcordances(ctx context.Context) (*Faceting, error) {
	return nil, ErrNotImplemented
}

// HasConcordance implements [Spelunker.HasConcordance] and always returns [ErrNotImplemented].
func (s *NullSpelunker) HasConcordance(ctx context.Context, pg_opts pagination.Options, namespace string, predicate string, value any, filters []Filter) (spr.StandardPlacesResults, pagination.Results, error) {
	return nil, nil, ErrNotImplemented
}

// HasConcordanceFaceted implements [Spelunker.HasConcordanceFaceted] and always returns [ErrNotImplemented].
func (s *NullSpelunker) HasConcordanceFaceted(ctx context.Context, namespace string, predicate string, value any, filters []Filter, facets []*Facet) ([]*Faceting, error) {
	return nil, ErrNotImplemented
}

// GetTags implements [Spelunker.GetTags] and always returns [ErrNotImplemented].
func (s *NullSpelunker) GetTags(ctx context.Context) (*Faceting, error) {
	return nil, ErrNotImplemented
}

// HasTag implements [Spelunker.HasTag] and always returns [ErrNotImplemented].
func (s *NullSpelunker) HasTag(ctx context.Context, pg_opts pagination.Options, tag string, filters []Filter) (spr.StandardPlacesResults, pagination.Results, error) {
	return nil, nil, ErrNotImplemented
}

// HasTagFaceted implements [Spelunker.HasTagFaceted] and always returns [ErrNotImplemented].
func (s *NullSpelunker) HasTagFaceted(ctx context.Context, tag string, filters []Filter, facets []*Facet) ([]*Faceting, error) {
	return nil, ErrNotImplemented
}

// VisitingNullIsland implements [Spelunker.VisitingNullIsland] and always returns [ErrNotImplemented].
func (s *NullSpelunker) VisitingNullIsland(ctx context.Context, pg_opts pagination.Options, filters []Filter) (spr.StandardPlacesResults, pagination.Results, error) {
	return nil, nil, ErrNotImplemented
}

// VisitingNullIslandFaceted implements [Spelunker.VisitingNullIslandFaceted] and always returns [ErrNotImplemented].
func (s *NullSpelunker) VisitingNullIslandFaceted(ctx context.Context, filters []Filter, facets []*Facet) ([]*Faceting, error) {
	return nil, ErrNotImplemented
}
