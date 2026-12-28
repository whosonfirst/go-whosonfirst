package query

import (
	"context"
	"fmt"

	"github.com/paulmach/orb"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// IntersectsSpatialFunction is a SpatialFunction that performs an intersects query.
type IntersectsSpatialFunction struct {
	// SpatialFunction is embedded to satisfy the interface; it is never set.
	SpatialFunction
}

func init() {
	MustRegisterSpatialFunction(context.Background(), "intersects", NewIntersectsSpatialFunction)
}

// NewIntersectsSpatialFunction returns a new IntersectsSpatialFunction. The URI is ignored.
func NewIntersectsSpatialFunction(ctx context.Context, uri string) (SpatialFunction, error) {
	q := &IntersectsSpatialFunction{}
	return q, nil
}

// Execute calls db.Intersects with "geom", which must be a Polygon or MultiPolygon, otherwise an error is returned.
func (q *IntersectsSpatialFunction) Execute(ctx context.Context, db database.SpatialDatabase, geom orb.Geometry, f ...spatial.Filter) (spr.StandardPlacesResults, error) {

	var poly orb.Geometry

	switch geom.GeoJSONType() {
	case "Polygon":
		poly = geom.(orb.Polygon)
	case "MultiPolygon":
		poly = geom.(orb.MultiPolygon)
	default:
		return nil, fmt.Errorf("Invalid geometry type")
	}

	return db.Intersects(ctx, poly, f...)
}
