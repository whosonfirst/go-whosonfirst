package placetypes

import (
	"github.com/whosonfirst/go-whosonfirst/v4/flags"
)

// NullFlag is a PlacetypeFlag that matches everything and has no placetype.
type NullFlag struct {
	flags.PlacetypeFlag
}

// NewNullFlag returns a new NullFlag. The error is always nil.
func NewNullFlag() (*NullFlag, error) {

	f := NullFlag{}
	return &f, nil
}

// MatchesAny always returns true.
func (f *NullFlag) MatchesAny(others ...flags.PlacetypeFlag) bool {
	return true
}

// MatchesAll always returns true.
func (f *NullFlag) MatchesAll(others ...flags.PlacetypeFlag) bool {
	return true
}

// Placetype returns an empty string.
func (f *NullFlag) Placetype() string {
	return ""
}

// String returns "NULL".
func (f *NullFlag) String() string {
	return "NULL"
}
