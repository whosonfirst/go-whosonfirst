package server

import (
	"context"
	"flag"
	"fmt"

	"github.com/sfomuseum/go-flags/flagset"
)

// RunOptions defines options for the spatial HTTP server application.
type RunOptions struct {
	// AuthenticatorURI is the sfomuseum/go-http-auth URI used to wrap the data and API handlers.
	AuthenticatorURI string
	// ServerURI is the aaronland/go-http-server URI used to listen for requests.
	ServerURI string
	// SpatialDatabaseURI is the spatial database URI.
	SpatialDatabaseURI string
	// PropertiesReaderURI is the reader URI used to append properties to results.
	PropertiesReaderURI string
	// IteratorSources maps iterator URIs to the sources to index at startup.
	IteratorSources map[string][]string
	// EnableCustomPlacetypes enables placetypes that are not part of the default specification.
	EnableCustomPlacetypes bool
	// CustomPlacetypes is a JSON-encoded string of custom placetype definitions.
	CustomPlacetypes string
	// IsWhosOnFirst signals that input data is WOF-flavoured GeoJSON. It is not currently set or used by this package.
	IsWhosOnFirst bool
	// EnableWWW serves the web interface, the placetypes API and the map configuration.
	EnableWWW bool
	// EnableGeoJSON enables GeoJSON output for point-in-polygon and intersects API calls.
	EnableGeoJSON bool
	// EnableGzip enables gzip-encoding for data-related and API handlers.
	EnableGzip bool
	// LogTimings emits timing metrics to the application's logger.
	LogTimings bool
	// MaxRequestBodyBytes is the maximum size of API request bodies. 0 uses the default (10 MiB); negative disables the limit.
	MaxRequestBodyBytes int64
	// EnableCORS enables CORS headers for data-related and API handlers.
	EnableCORS bool
	// CORSOrigins are the origins allowed to make CORS requests.
	CORSOrigins []string
	// CORSAllowCredentials allows HTTP credentials to be included in CORS requests.
	CORSAllowCredentials bool
	// PathPing is the URL of the ping (health check) handler.
	PathPing string
	// PathAPI is the root URL for all API handlers.
	PathAPI string

	// MapProvider is the map provider to use. Valid options are: leaflet, protomaps.
	MapProvider string
	// MapTileURI is a valid Leaflet tile layer URI.
	MapTileURI string
	// InitialView is a comma-separated string indicating the map's initial view. Valid options are: 'LON,LAT', 'LON,LAT,ZOOM' or 'MINX,MINY,MAXX,MAXY'.
	InitialView string
	// LeafletStyle is a custom Leaflet style definition for geometries. This may either be a JSON-encoded string or a path on disk.
	LeafletStyle string
	// LeafletPointStyle is a custom Leaflet style definition for points. This may either be a JSON-encoded string or a path on disk.
	LeafletPointStyle string
	// ProtomapsTheme is a valid Protomaps theme label.
	ProtomapsTheme string
}

// RunOptionsFromFlagSet parses fs, applies WHOSONFIRST-prefixed environment variables to its flags
// and returns a RunOptions derived from the result.
func RunOptionsFromFlagSet(ctx context.Context, fs *flag.FlagSet) (*RunOptions, error) {

	flagset.Parse(fs)

	err := flagset.SetFlagsFromEnvVars(fs, "WHOSONFIRST")

	if err != nil {
		return nil, fmt.Errorf("Failed to set flags from environment variables, %v", err)
	}

	iterator_sources := iterator_uris.AsMap()

	opts := &RunOptions{
		AuthenticatorURI: authenticator_uri,
		ServerURI:        server_uri,

		SpatialDatabaseURI:     spatial_database_uri,
		PropertiesReaderURI:    properties_reader_uri,
		IteratorSources:        iterator_sources,
		EnableCustomPlacetypes: enable_custom_placetypes,
		CustomPlacetypes:       custom_placetypes,

		EnableWWW:     enable_www,
		EnableGeoJSON: enable_geojson,
		EnableGzip:    enable_gzip,
		PathPing:      path_ping,
		PathAPI:       path_api,

		LogTimings:           log_timings,
		MaxRequestBodyBytes:  max_request_body_bytes,
		EnableCORS:           enable_cors,
		CORSOrigins:          cors_origins,
		CORSAllowCredentials: cors_allow_credentials,

		MapProvider:       map_provider,
		MapTileURI:        map_tile_uri,
		InitialView:       initial_view,
		LeafletStyle:      leaflet_style,
		LeafletPointStyle: leaflet_point_style,
		ProtomapsTheme:    protomaps_theme,
	}

	return opts, nil
}
