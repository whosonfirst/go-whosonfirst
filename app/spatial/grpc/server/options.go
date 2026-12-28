package server

import (
	"context"
	"flag"

	"github.com/sfomuseum/go-flags/flagset"
)

// RunOptions defines options for the gRPC spatial server application.
type RunOptions struct {
	// Host is the host to listen for requests on.
	Host string
	// Port is the port to listen for requests on.
	Port int
	// SpatialDatabaseURI is the spatial database URI.
	SpatialDatabaseURI string `json:"spatial_database_uri"`
	// PropertiesReaderURI is the reader URI used to append properties to results.
	PropertiesReaderURI string `json:"properties_reader_uri"`
	// IteratorSources maps iterator URIs to the sources to index at startup.
	IteratorSources map[string][]string `json:"iterator_sources"`
	// EnableCustomPlacetypes enables placetypes that are not part of the default specification.
	EnableCustomPlacetypes bool `json:"enable_custom_placetypes"`
	// CustomPlacetypes is a JSON-encoded string of custom placetype definitions.
	CustomPlacetypes string `json:"custom_placetypes"`
	// IsWhosOnFirst signals that input data is WOF-flavoured GeoJSON. It is not currently used by RunWithOptions.
	IsWhosOnFirst bool `json:"is_whosonfirst"`
}

// RunOptionsFromFlagSet parses fs, applies WHOSONFIRST-prefixed environment variables to its flags
// and returns a RunOptions derived from the result.
func RunOptionsFromFlagSet(ctx context.Context, fs *flag.FlagSet) (*RunOptions, error) {

	flagset.Parse(fs)

	err := flagset.SetFlagsFromEnvVars(fs, "WHOSONFIRST")

	if err != nil {
		return nil, err
	}

	iterator_sources := iterator_uris.AsMap()

	opts := &RunOptions{
		Host:                   host,
		Port:                   port,
		SpatialDatabaseURI:     spatial_database_uri,
		PropertiesReaderURI:    properties_reader_uri,
		IteratorSources:        iterator_sources,
		EnableCustomPlacetypes: enable_custom_placetypes,
		CustomPlacetypes:       custom_placetypes,
		IsWhosOnFirst:          is_wof,
	}

	return opts, nil
}
