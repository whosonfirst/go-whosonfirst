package query

import (
	"context"
	"fmt"

	"github.com/paulmach/orb"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// PointInPolygonSpatialFunction is a SpatialFunction that performs a point-in-polygon query.
type PointInPolygonSpatialFunction struct {
	// SpatialFunction is embedded to satisfy the interface; it is never set.
	SpatialFunction
}

func init() {
	MustRegisterSpatialFunction(context.Background(), "pip", NewPointInPolygonSpatialFunction)
}

// NewPointInPolygonSpatialFunction returns a new PointInPolygonSpatialFunction. The URI is ignored.
func NewPointInPolygonSpatialFunction(ctx context.Context, uri string) (SpatialFunction, error) {
	q := &PointInPolygonSpatialFunction{}
	return q, nil
}

// Execute calls db.PointInPolygon with "geom", which must be a Point, otherwise an error is returned.
func (q *PointInPolygonSpatialFunction) Execute(ctx context.Context, db database.SpatialDatabase, geom orb.Geometry, f ...spatial.Filter) (spr.StandardPlacesResults, error) {

	var pt orb.Point

	switch geom.GeoJSONType() {
	case "Point":
		pt = geom.(orb.Point)
	default:
		return nil, fmt.Errorf("Invalid geometry type")
	}

	return db.PointInPolygon(ctx, &pt, f...)
}
