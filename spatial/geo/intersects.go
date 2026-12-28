package geo

import (
	"github.com/paulmach/orb"
	"github.com/paulmach/orb/encoding/wkt"
	"github.com/peterstace/simplefeatures/geom"
)

// Intersects returns true if the geometries g1 and g2 intersect. Both are converted to WKT and evaluated using
// simplefeatures; an error is returned if either cannot be parsed.
//
// See https://pkg.go.dev/github.com/peterstace/simplefeatures/geom#Intersects
func Intersects(g1 orb.Geometry, g2 orb.Geometry) (bool, error) {

	g1_wkt := wkt.MarshalString(g1)
	g2_wkt := wkt.MarshalString(g2)

	simple_g1, err := geom.UnmarshalWKT(g1_wkt)

	if err != nil {
		return false, err
	}

	simple_g2, err := geom.UnmarshalWKT(g2_wkt)

	if err != nil {
		return false, err
	}

	return geom.Intersects(simple_g1, simple_g2), nil
}
