package geo

import (
	"errors"

	"github.com/paulmach/orb"
)

// NewCoordinate returns a new `orb.Point` instance derived from x (longitude) and y (latitude). It returns an error
// if either is out of range.
func NewCoordinate(x float64, y float64) (*orb.Point, error) {

	if !IsValidLatitude(y) {
		return nil, errors.New("Invalid latitude")
	}

	if !IsValidLongitude(x) {
		return nil, errors.New("Invalid longitude")
	}

	coord := &orb.Point{x, y}
	return coord, nil
}
