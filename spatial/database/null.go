package database

import (
	"context"

	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

func init() {
	MustRegisterSpatialDatabase(context.Background(), "null", NewNullSpatialDatabase)
}

// NullSpatialDatabase is a SpatialDatabase that indexes nothing and always returns empty results.
type NullSpatialDatabase struct {
	SpatialDatabase
}

// NewNullSpatialDatabase returns a new NullSpatialDatabase. The URI is ignored.
func NewNullSpatialDatabase(ctx context.Context, uri string) (SpatialDatabase, error) {
	db := &NullSpatialDatabase{}
	return db, nil
}

// NullResults is a StandardPlacesResults that always contains no results.
type NullResults struct {
	spr.StandardPlacesResults `json:",omitempty"`
}

// Results returns an empty list of results.
func (r *NullResults) Results() []spr.StandardPlacesResult {
	return make([]spr.StandardPlacesResult, 0)
}

// NewNullResults returns a new, empty, NullResults.
func NewNullResults() spr.StandardPlacesResults {
	r := &NullResults{}
	return r
}
