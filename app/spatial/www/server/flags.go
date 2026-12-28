package server

import (
	"flag"
	"fmt"
	"os"
	"sort"

	"github.com/aaronland/go-http/v5/maps"
	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	iter_flags "github.com/whosonfirst/go-whosonfirst/v5/iterate/flags"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
)

// path_api is the value of the -path-api flag: the root URL for all API handlers.
var path_api string

// path_ping is the value of the -path-ping flag: the URL for the ping (health check) handler.
var path_ping string

// enable_www is the value of the -enable-www flag: serve the web interface, the placetypes API and the map configuration.
var enable_www bool

// enable_geojson is the value of the -enable-geojson flag: enable GeoJSON output for point-in-polygon and intersects API calls.
var enable_geojson bool

// enable_cors is the value of the -enable-cors flag: enable CORS headers for data-related and API handlers.
var enable_cors bool

// cors_allow_credentials is the value of the -cors-allow-credentials flag: allow HTTP credentials in CORS requests.
var cors_allow_credentials bool

// cors_origins holds the values of the -cors-origin flag: hosts to allow CORS requests from.
var cors_origins multi.MultiCSVString

// enable_gzip is the value of the -enable-gzip flag: enable gzip-encoding for data-related and API handlers.
var enable_gzip bool

// server_uri is the value of the -server-uri flag: a valid aaronland/go-http-server URI.
var server_uri string

// authenticator_uri is the value of the -authenticator-uri flag: a valid sfomuseum/go-http-auth URI.
var authenticator_uri string

// log_timings is the value of the -log-timings flag: emit timing metrics to the application's logger.
var log_timings bool

// max_request_body_bytes is the value of the -max-request-body-bytes flag.
var max_request_body_bytes int64

// spatial_database_uri is the value of the -spatial-database-uri flag.
var spatial_database_uri string

// properties_reader_uri is the value of the -properties-reader-uri flag.
var properties_reader_uri string

// enable_custom_placetypes is the value of the -enable-custom-placetypes flag.
var enable_custom_placetypes bool

// custom_placetypes is the value of the -custom-placetypes flag.
var custom_placetypes string

// iterator_uris holds the values of the -iterator-uri flag.
var iterator_uris iter_flags.MultiCSVIteratorURIFlag

// initial_view is the value of the -initial-view flag.
var initial_view string

// map_provider is the value of the -map-provider flag.
var map_provider string

// map_tile_uri is the value of the -map-tile-uri flag.
var map_tile_uri string

// protomaps_theme is the value of the -protomaps-theme flag.
var protomaps_theme string

// leaflet_style is the value of the -leaflet_style flag.
var leaflet_style string

// leaflet_point_style is the value of the -leaflet_point_style flag.
var leaflet_point_style string

// DefaultFlagSet returns a new flag set defining the flags used by the spatial HTTP server. The returned error is always nil.
func DefaultFlagSet() (*flag.FlagSet, error) {

	fs := flagset.NewFlagSet("server")

	available_databases := database.Schemes()
	desc_databases := fmt.Sprintf("A valid whosonfirst/go-whosonfirst-spatial/data.SpatialDatabase URI. options are: %s", available_databases)

	fs.StringVar(&spatial_database_uri, "spatial-database-uri", "rtree://", desc_databases)

	available_readers := reader.ReaderSchemes()
	desc_readers := fmt.Sprintf("A valid whosonfirst/go-reader.Reader URI. Available options are: %s", available_readers)

	fs.StringVar(&properties_reader_uri, "properties-reader-uri", "", fmt.Sprintf("%s. If the value is {spatial-database-uri} then the value of the '-spatial-database-uri' implements the reader.Reader interface and will be used.", desc_readers))

	fs.BoolVar(&enable_custom_placetypes, "enable-custom-placetypes", false, "Enable wof:placetype values that are not explicitly defined in the whosonfirst/go-whosonfirst-placetypes repository.")

	fs.StringVar(&custom_placetypes, "custom-placetypes", "", "A JSON-encoded string containing custom placetypes defined using the syntax described in the whosonfirst/go-whosonfirst-placetypes repository.")

	modes := iterate.IteratorSchemes()
	sort.Strings(modes)

	desc_iter := iter_flags.IteratorURIFlagDescription()
	desc_iter = fmt.Sprintf("Zero or more URIs denoting data sources to use for indexing the spatial database at startup. %s", desc_iter)

	fs.Var(&iterator_uris, "iterator-uri", desc_iter)

	fs.StringVar(&server_uri, "server-uri", "http://localhost:8080", "A valid aaronland/go-http-server URI.")

	fs.StringVar(&authenticator_uri, "authenticator-uri", "null://", "A valid sfomuseum/go-http-auth URI.")

	fs.BoolVar(&enable_www, "enable-www", false, "Enable the interactive /debug endpoint to query points and display results.")

	fs.BoolVar(&enable_geojson, "enable-geojson", false, "Enable GeoJSON output for point-in-polygon API calls.")

	fs.BoolVar(&enable_cors, "enable-cors", false, "Enable CORS headers for data-related and API handlers.")
	fs.BoolVar(&cors_allow_credentials, "cors-allow-credentials", false, "Allow HTTP credentials to be included in CORS requests.")

	fs.Var(&cors_origins, "cors-origin", "One or more hosts to allow CORS requests from; may be a comma-separated list.")

	fs.BoolVar(&enable_gzip, "enable-gzip", false, "Enable gzip-encoding for data-related and API handlers.")

	fs.StringVar(&path_api, "path-api", "/api", "The root URL for all API handlers")
	fs.StringVar(&path_ping, "path-ping", "/health/ping", "The URL for the ping (health check) handler")

	fs.Int64Var(&max_request_body_bytes, "max-request-body-bytes", 0, "The maximum size (in bytes) of API request bodies. 0 uses the default (10 MiB); a negative value disables the limit.")
	fs.BoolVar(&log_timings, "log-timings", false, "Emit timing metrics to the application's logger")

	fs.StringVar(&map_provider, "map-provider", "leaflet", "Valid options are: leaflet, protomaps")
	fs.StringVar(&map_tile_uri, "map-tile-uri", maps.LEAFLET_OSM_TILE_URL, "A valid Leaflet tile layer URI. See documentation for special-case (interpolated tile) URIs.")
	fs.StringVar(&protomaps_theme, "protomaps-theme", "white", "A valid Protomaps theme label.")
	fs.StringVar(&leaflet_style, "leaflet_style", "", "A custom Leaflet style definition for geometries. This may either be a JSON-encoded string or a path on disk.")
	fs.StringVar(&leaflet_point_style, "leaflet_point_style", "", "A custom Leaflet style definition for points. This may either be a JSON-encoded string or a path on disk.")
	fs.StringVar(&initial_view, "initial-view", "", "A comma-separated string indicating the map's initial view. Valid options are: 'LON,LAT', 'LON,LAT,ZOOM' or 'MINX,MINY,MAXX,MAXY'.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Configures and runs the spatial web server.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	return fs, nil
}
