package request

import (
	"github.com/paulmach/orb"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/grpc/spatial"
)

// CoordsFromPointInPolygonRequest returns the request's longitude and latitude as an orb.Point. The error is always nil.
func CoordsFromPointInPolygonRequest(req *spatial.PointInPolygonRequest) (orb.Point, error) {

	lat := float64(req.Latitude)
	lon := float64(req.Longitude)

	return orb.Point{lon, lat}, nil
}
