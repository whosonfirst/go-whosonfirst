package spr

import (
	"github.com/sfomuseum/go-edtf"
	"github.com/whosonfirst/go-whosonfirst/v5/flags"
)

// StandardPlacesResult is an interface which defines the minimum set of methods that a system working with a collection of Who's On First (WOF) records must implement for any given record. Not all records are the same so the SPR interface is meant to serve as a baseline for common data that describes every record.
type StandardPlacesResult interface {
	// Id returns the unique ID of the place result.
	Id() string
	// ParentId returns the unique parent ID of the place result.
	ParentId() string
	// Name returns the name of the place result.
	Name() string
	// Placetype returns the Who's On First placetype of the place result.
	Placetype() string
	// Country returns the two-letter country code of the place result.
	Country() string
	// Repo returns the (Git) repository name where the source record for the place result is stored.
	Repo() string
	// Path returns the relative path for the Who's On First record associated with the place result.
	Path() string
	// URI returns the fully-qualified URI (URL) for the Who's On First record associated with the place result.
	URI() string
	// Inception returns the EDTF inception date of the place result.
	Inception() *edtf.EDTFDate
	// Cessation returns the EDTF cessation date of the place result.
	Cessation() *edtf.EDTFDate
	// Latitude returns the latitude for the principal centroid (typically "label") of the place result.
	Latitude() float64
	// Longitude returns the longitude for the principal centroid (typically "label") of the place result.
	Longitude() float64
	// MinLatitude returns the minimum latitude of the bounding box of the place result.
	MinLatitude() float64
	// MinLongitude returns the minimum longitude of the bounding box of the place result.
	MinLongitude() float64
	// MaxLatitude returns the maximum latitude of the bounding box of the place result.
	MaxLatitude() float64
	// MaxLongitude returns the maximum longitude of the bounding box of the place result.
	MaxLongitude() float64
	// IsCurrent returns the Who's On First "existential" flag denoting whether the place result is "current" or not.
	IsCurrent() flags.ExistentialFlag
	// IsCeased returns the Who's On First "existential" flag denoting whether the place result is "ceased" or not.
	IsCeased() flags.ExistentialFlag
	// IsDeprecated returns the Who's On First "existential" flag denoting whether the place result is deprecated or not.
	IsDeprecated() flags.ExistentialFlag
	// IsSuperseded returns the Who's On First "existential" flag denoting whether the place result has been superseded.
	IsSuperseded() flags.ExistentialFlag
	// IsSuperseding returns the Who's On First "existential" flag denoting whether the place result supersedes other records.
	IsSuperseding() flags.ExistentialFlag
	// SupersededBy returns the list of Who's On First IDs that supersede the place result.
	SupersededBy() []int64
	// Supersedes returns the list of Who's On First IDs that are superseded by the place result.
	Supersedes() []int64
	// BelongsTo returns the list of Who's On First IDs that are ancestors of the place result.
	BelongsTo() []int64
	// LastModified returns the Unix timestamp indicating when the place result was last modified.
	LastModified() int64
}

// StandardPlacesResults provides an interface for returning a list of `StandardPlacesResult` results
type StandardPlacesResults interface {
	// Results returns a list of `StandardPlacesResult` instances.
	Results() []StandardPlacesResult
}
