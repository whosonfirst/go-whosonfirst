package geo

import (
	"github.com/paulmach/orb"
	"github.com/whosonfirst/go-whosonfirst/v5/geo"
)

// FindInnerPoint delegates label placement to the shared geo package.
func FindInnerPoint(geom orb.Geometry) (orb.Point, bool) {
	return geo.FindInnerPoint(geom)
}
