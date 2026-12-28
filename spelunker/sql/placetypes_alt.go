package sql

import (
	"context"

	"github.com/aaronland/go-pagination"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	wof_spr "github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// GetAlternatePlacetypes is not implemented for SQLSpelunker databases and always returns `spelunker.ErrNotImplemented`.
func (s *SQLSpelunker) GetAlternatePlacetypes(ctx context.Context) (*spelunker.Faceting, error) {
	return nil, spelunker.ErrNotImplemented
}

// HasAlternatePlacetype is not implemented for SQLSpelunker databases and always returns `spelunker.ErrNotImplemented`.
func (s *SQLSpelunker) HasAlternatePlacetype(ctx context.Context, pg_opts pagination.Options, pt string, filters []spelunker.Filter) (wof_spr.StandardPlacesResults, pagination.Results, error) {
	return nil, nil, spelunker.ErrNotImplemented
}

// HasAlternatePlacetypeFaceted is not implemented for SQLSpelunker databases and always returns `spelunker.ErrNotImplemented`.
func (s *SQLSpelunker) HasAlternatePlacetypeFaceted(ctx context.Context, pt string, filters []spelunker.Filter, facets []*spelunker.Facet) ([]*spelunker.Faceting, error) {
	return nil, spelunker.ErrNotImplemented
}
