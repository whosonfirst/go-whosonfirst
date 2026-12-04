package spatial

import (
	"github.com/whosonfirst/go-whosonfirst/v4/flags"
)

// Filter defines methods for testing the properties of a record. Each method returns true if the value matches the filter.
type Filter interface {
	// HasPlacetypes returns true if the placetype matches one of the filter's placetypes.
	HasPlacetypes(flags.PlacetypeFlag) bool
	// MatchesInception returns true if the inception date matches the filter's inception date.
	MatchesInception(flags.DateFlag) bool
	// MatchesCessation returns true if the cessation date matches the filter's cessation date.
	MatchesCessation(flags.DateFlag) bool
	// IsCurrent returns true if the "is current" flag matches one of the filter's values.
	IsCurrent(flags.ExistentialFlag) bool
	// IsDeprecated returns true if the "is deprecated" flag matches one of the filter's values.
	IsDeprecated(flags.ExistentialFlag) bool
	// IsCeased returns true if the "is ceased" flag matches one of the filter's values.
	IsCeased(flags.ExistentialFlag) bool
	// IsSuperseded returns true if the "is superseded" flag matches one of the filter's values.
	IsSuperseded(flags.ExistentialFlag) bool
	// IsSuperseding returns true if the "is superseding" flag matches one of the filter's values.
	IsSuperseding(flags.ExistentialFlag) bool
	// IsAlternateGeometry returns true if the alternate geometry flag matches the filter's alternate geometry flag.
	IsAlternateGeometry(flags.AlternateGeometryFlag) bool
	// HasAlternateGeometry returns true if the alternate geometry flag matches one of the filter's alternate geometry flags.
	HasAlternateGeometry(flags.AlternateGeometryFlag) bool
}
