package server

import (
	"flag"
	"fmt"
	"os"

	"github.com/aaronland/go-http/v5/maps"
	"github.com/sfomuseum/go-flags/flagset"
)

// server_uri is the value of the -server-uri flag.
var server_uri string

// spelunker_uri is the value of the -spelunker-uri flag.
var spelunker_uri string

// authenticator_uri is the value of the -authenticator-uri flag.
var authenticator_uri string

// altcha_uri is the value of the -altcha-uri flag.
var altcha_uri string

// altcha_secret_uri is the value of the -altcha-secret-uri flag.
var altcha_secret_uri string

// altcha_session_secret_uri is the value of the -altcha-session-secret-uri flag.
var altcha_session_secret_uri string

// map_provider is the value of the -map-provider flag.
var map_provider string

// map_tile_uri is the value of the -map-tile-uri flag.
var map_tile_uri string

// protomaps_theme is the value of the -protomaps-theme flag.
var protomaps_theme string

// protomaps_max_data_zoom is the value of the -protomaps-max-data-zoom flag.
var protomaps_max_data_zoom int

// root_url is the value of the -root-url flag. If empty it is set to server_uri.
var root_url string

// verbose is the value of the -verbose flag.
var verbose bool

// DefaultFlagSet returns a new flag set defining the flags used by the Spelunker web application.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("spelunker")

	fs.StringVar(&server_uri, "server-uri", "http://localhost:8080", "A valid `aaronland/go-http/v5/server.Server URI.")
	fs.StringVar(&spelunker_uri, "spelunker-uri", "null://", "A URI in the form of '{SPELUNKER_SCHEME}://{IMPLEMENTATION_DETAILS}' referencing the underlying Spelunker database. For example: sql://sqlite?dsn=spelunker.db")
	fs.StringVar(&authenticator_uri, "authenticator-uri", "null://", "A valid aaronland/go-http/v5/auth.Authenticator URI. This is future-facing work and can be ignored for now.")
	fs.StringVar(&altcha_uri, "altcha-uri", "null://", "A valid aaronland/go-http/v5/altcha.Gate URI. Use altcha:// to require a proof-of-work session for record, search and listing pages, or debug:// to do so with random secrets for local development.")
	fs.StringVar(&altcha_secret_uri, "altcha-secret-uri", "", "A valid gocloud.dev/runtimevar URI. It is used to derive the ?secret= parameter of -altcha-uri if its value is {secret}.")
	fs.StringVar(&altcha_session_secret_uri, "altcha-session-secret-uri", "", "A valid gocloud.dev/runtimevar URI. It is used to derive the ?session-secret= parameter of -altcha-uri if its value is {session-secret}.")

	fs.StringVar(&map_provider, "map-provider", "leaflet", "Valid options are: leaflet, protomaps")
	fs.StringVar(&map_tile_uri, "map-tile-uri", maps.LEAFLET_OSM_TILE_URL, "A valid Leaflet tile layer URI. See documentation for special-case (interpolated tile) URIs.")
	fs.StringVar(&protomaps_theme, "protomaps-theme", "white", "A valid Protomaps theme label.")
	fs.IntVar(&protomaps_max_data_zoom, "protomaps-max-data-zoom", 15, "The maximum zoom (tile) level for data in a PMTiles database")

	fs.StringVar(&root_url, "root-url", "", "The root URL for all public-facing URLs and links. If empty then the value of the -server-uri flag will be used.")

	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Start the Spelunker web application.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
