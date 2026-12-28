package geometry

import (
	"github.com/whosonfirst/go-whosonfirst/v5/flags"
)

// NullAlternateGeometryFlag is an AlternateGeometryFlag that matches everything and is not an alternate geometry.
type NullAlternateGeometryFlag struct {
	// AlternateGeometryFlag is the embedded interface; it is left nil and its methods are implemented by
	// NullAlternateGeometryFlag.
	flags.AlternateGeometryFlag
}

// NewNullAlternateGeometryFlag returns a new NullAlternateGeometryFlag. The error is always nil.
func NewNullAlternateGeometryFlag() (flags.AlternateGeometryFlag, error) {

	n := NullAlternateGeometryFlag{}
	return &n, nil
}

// MatchesAny always returns true.
func (f *NullAlternateGeometryFlag) MatchesAny(others ...flags.AlternateGeometryFlag) bool {
	return true
}

// MatchesAll always returns true.
func (f *NullAlternateGeometryFlag) MatchesAll(others ...flags.AlternateGeometryFlag) bool {
	return true
}

// IsAlternateGeometry always returns false.
func (f *NullAlternateGeometryFlag) IsAlternateGeometry() bool {
	return false
}

// Label returns an empty string.
func (f *NullAlternateGeometryFlag) Label() string {
	return ""
}

// String returns "NULL".
func (f *NullAlternateGeometryFlag) String() string {
	return "NULL"
}
