package intersects

import (
	"context"
	"flag"

	"github.com/sfomuseum/go-flags/flagset"
)

// RunOptions defines options for the intersects application.
type RunOptions struct {
	// Mode is the runtime mode: "cli" or "lambda".
	Mode string `json:"mode"`
	// Verbose enables debug logging.
	Verbose bool `json:"verbose"`
	// IteratorSources maps iterator URIs to the sources to index at startup.
	IteratorSources map[string][]string `json:"iterator_sources"`
	// SpatialDatabaseURI is the spatial database URI.
	SpatialDatabaseURI string `json:"spatial_database_uri"`
	// PropertiesReaderURI is the reader URI used to append properties to results.
	PropertiesReaderURI string `json:"properties_reader_uri"`
	// EnableCustomPlacetypes enables placetypes that are not part of the default specification.
	EnableCustomPlacetypes bool `json:"enable_custom_placetypes"`
	// CustomPlacetypes is a JSON-encoded string of custom placetype definitions.
	CustomPlacetypes string `json:"custom_placetypes"`
	// IsWhosOnFirst signals that input data is WOF-flavoured GeoJSON. It is not currently set or used by this package.
	IsWhosOnFirst bool `json:"is_whosonfirst"`
	// GeometrySource is where the query geometry is read from: "file", "stdin" or (any other value) GeometryValue itself.
	GeometrySource string `json:"geometry_source"`
	// GeometryType is the query geometry encoding: "geojson", "wkt" or (any other value) a bounding box.
	GeometryType string `json:"geometry_type"`
	// GeometryValue is the encoded geometry, or the path of the file containing it.
	GeometryValue string `json:"geometry_value"`
	// Placetypes restricts results to these placetypes.
	Placetypes []string `json:"placetypes,omitempty"`
	// Geometries selects which geometries are queried: "all", "alt" or "default".
	Geometries string `json:"geometries,omitempty"`
	// AlternateGeometries restricts results to these alternate geometry labels.
	AlternateGeometries []string `json:"alternate_geometries,omitempty"`
	// IsCurrent restricts results by existential flag (-1, 0, 1).
	IsCurrent []int64 `json:"is_current,omitempty"`
	// IsCeased restricts results by existential flag (-1, 0, 1).
	IsCeased []int64 `json:"is_ceased,omitempty"`
	// IsDeprecated restricts results by existential flag (-1, 0, 1).
	IsDeprecated []int64 `json:"is_deprecated,omitempty"`
	// IsSuperseded restricts results by existential flag (-1, 0, 1).
	IsSuperseded []int64 `json:"is_superseded,omitempty"`
	// IsSuperseding restricts results by existential flag (-1, 0, 1).
	IsSuperseding []int64 `json:"is_superseding,omitempty"`
	// InceptionDate is an EDTF date string used to filter results by inception.
	InceptionDate string `json:"inception_date,omitempty"`
	// CessationDate is an EDTF date string used to filter results by cessation.
	CessationDate string `json:"cessation_date,omitempty"`
	// Properties are the Who's On First properties to append to each result.
	Properties []string `json:"properties,omitempty"`
	// Sort lists the sort URIs used to order results.
	Sort []string `json:"sort,omitempty"`
}

// RunOptionsFromFlagSet parses fs, applies WHOSONFIRST-prefixed environment variables to its flags
// and returns a RunOptions derived from the result.
func RunOptionsFromFlagSet(ctx context.Context, fs *flag.FlagSet) (*RunOptions, error) {

	flagset.Parse(fs)

	err := flagset.SetFlagsFromEnvVars(fs, "WHOSONFIRST")

	if err != nil {
		return nil, err
	}

	opts := &RunOptions{
		Mode:                   mode,
		Verbose:                verbose,
		SpatialDatabaseURI:     spatial_database_uri,
		PropertiesReaderURI:    properties_reader_uri,
		EnableCustomPlacetypes: enable_custom_placetypes,
		CustomPlacetypes:       custom_placetypes,
		GeometrySource:         geom_source,
		GeometryType:           geom_type,
		GeometryValue:          geom_value,
		Placetypes:             placetypes,
		Geometries:             geometries,
		AlternateGeometries:    alt_geoms,
		IsCurrent:              is_current,
		IsCeased:               is_ceased,
		IsDeprecated:           is_deprecated,
		IsSuperseded:           is_superseded,
		IsSuperseding:          is_superseding,
		InceptionDate:          inception,
		CessationDate:          cessation,
		Properties:             props,
		Sort:                   sort_uris,
	}

	if len(iterator_uris) > 0 {

		opts.IteratorSources = iterator_uris.AsMap()
	}

	return opts, nil
}
