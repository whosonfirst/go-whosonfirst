package database

// Implement the whosonfirst/go-whosonfirst/v5/spatial.SpatialAPI interface.

import (
	"context"
	"iter"

	"github.com/paulmach/orb"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// PointInPolygon always returns empty results.
func (db *NullSpatialDatabase) PointInPolygon(context.Context, *orb.Point, ...spatial.Filter) (spr.StandardPlacesResults, error) {
	return NewNullResults(), nil
}

// PointInPolygonWithIterator returns an empty sequence of point-in-polygon results.
func (db *NullSpatialDatabase) PointInPolygonWithIterator(context.Context, *orb.Point, ...spatial.Filter) iter.Seq2[spr.StandardPlacesResult, error] {
	return func(yield func(spr.StandardPlacesResult, error) bool) {}
}

// Intersects always returns empty results.
func (db *NullSpatialDatabase) Intersects(context.Context, orb.Geometry, ...spatial.Filter) (spr.StandardPlacesResults, error) {
	return NewNullResults(), nil
}

// IntersectsWithIterator returns an empty sequence of intersects results.
func (db *NullSpatialDatabase) IntersectsWithIterator(context.Context, orb.Geometry, ...spatial.Filter) iter.Seq2[spr.StandardPlacesResult, error] {
	return func(yield func(spr.StandardPlacesResult, error) bool) {}
}
