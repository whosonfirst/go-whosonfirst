package request

import (
	"testing"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/grpc/spatial"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/query"
)

func TestNewPointInPolygonRequestUnexpectedCoordinates(t *testing.T) {

	for name, geom := range map[string]*geojson.Geometry{
		"pointer": geojson.NewGeometry(&orb.Point{1, 2}),
		"missing": {Type: "Point"},
		"nil":     nil,
	} {
		_, err := NewPointInPolygonRequest(&query.SpatialQuery{Geometry: geom})

		if err == nil {
			t.Errorf("Expected an error for %s coordinates", name)
		}
	}
}

func TestSPRFilterFromPointInPolygonRequestGeometries(t *testing.T) {

	for _, geometries := range []string{"", "all", "alt", "default"} {

		_, err := SPRFilterFromPointInPolygonRequest(&spatial.PointInPolygonRequest{Geometries: geometries})

		if err != nil {
			t.Errorf("Failed to create filter for geometries '%s', %v", geometries, err)
		}
	}
}
