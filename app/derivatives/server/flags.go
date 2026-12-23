package server

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
)

// server_uri is the value of the -server-uri flag.
var server_uri string

// provider_uri is the value of the -provider-uri flag.
var provider_uri string

// reader_uri is the value of the -reader-uri flag.
var reader_uri string

// path_geojson is the value of the -path-geojson flag.
var path_geojson string

// path_geojson_alt holds the values of the -path-geojson-alt flag.
var path_geojson_alt multi.MultiCSVString

// path_geojsonld is the value of the -path-geojsonld flag.
var path_geojsonld string

// path_geojsonld_alt holds the values of the -path-geojsonld-alt flag.
var path_geojsonld_alt multi.MultiCSVString

// path_navplace is the value of the -path-navplace flag.
var path_navplace string

// path_navplace_alt holds the values of the -path-navaplace-alt (sic) flag.
var path_navplace_alt multi.MultiCSVString

// path_select is the value of the -path-select flag.
var path_select string

// path_select_alt holds the values of the -path-select-alt flag.
var path_select_alt multi.MultiCSVString

// path_spr is the value of the -path-spr flag.
var path_spr string

// path_spr_alt holds the values of the -path-spr-alt flag.
var path_spr_alt multi.MultiCSVString

// path_svg is the value of the -path-svg flag.
var path_svg string

// path_svg_alt holds the values of the -path-svg-alt flag.
var path_svg_alt multi.MultiCSVString

// path_wkt is the value of the -path-wkt flag.
var path_wkt string

// path_wkt_alt holds the values of the -path-wkt-alt flag.
var path_wkt_alt multi.MultiCSVString

// navplace_max_features is the value of the -navplace-max-features flag.
var navplace_max_features int

// enable_cors is the value of the -enable-cors flag.
var enable_cors bool

// cors_allowed_origins holds the values of the -cors-allowed-origin flag.
var cors_allowed_origins multi.MultiCSVString

// verbose is the value of the -verbose flag.
var verbose bool

// DefaultFlagSet returns a new flag set defining the flags used by the derivatives server application.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("server")

	fs.StringVar(&server_uri, "server-uri", "http://localhost:8080", "A registered aaronland/go-http/v5/server.Server URI.")
	fs.StringVar(&provider_uri, "provider-uri", "reader://?reader-uri=https://data.whosonfirst.org", "A registered whosonfirst/go-whosonfirst/v5/derivatives.Provider URI.")
	fs.StringVar(&reader_uri, "reader-uri", "", "If not-empty and the -provider-uri flag contains the string '{reader_uri}' the value of this flag will be used to replace the '{reader_uri}' placeholder in the -provider-uri flag.")

	fs.StringVar(&path_geojson, "path-geojson", "/id/{id}/geojson", "The default path to serve GeoJSON requests from.")
	fs.Var(&path_geojson_alt, "path-geojson-alt", "Zero or more alternate paths to serve GeoJSON requests from.")

	fs.StringVar(&path_geojsonld, "path-geojsonld", "/id/{id}/geojsonld", "The default path to serve GeoJSONLD requests from.")
	fs.Var(&path_geojsonld_alt, "path-geojsonld-alt", "Zero or more alternate paths to serve GeoJSONLD requests from.")

	fs.StringVar(&path_navplace, "path-navplace", "/id/{id}/navplace", "The default path to serve IIIF NavPlace requests from.")
	fs.Var(&path_navplace_alt, "path-navaplace-alt", "Zero or more alternate paths to serve IIIF NavPlace requests from.")

	fs.StringVar(&path_select, "path-select", "/id/{id}/select", "The default path to serve select requests from.")
	fs.Var(&path_select_alt, "path-select-alt", "Zero or more alternate paths to serve select requests from.")

	fs.StringVar(&path_spr, "path-spr", "/id/{id}/spr", "The default path to serve standard place result (SPR) requests from.")
	fs.Var(&path_spr_alt, "path-spr-alt", "Zero or more alternate paths to serve standard place result (SPR) requests from.")

	fs.StringVar(&path_svg, "path-svg", "/id/{id}/svg", "The default path to serve SVG requests from.")
	fs.Var(&path_svg_alt, "path-svg-alt", "Zero or more alternate paths to serve SVG requests from.")

	fs.StringVar(&path_wkt, "path-wkt", "/id/{id}/wkt", "The default path to serve WKT requests from.")
	fs.Var(&path_wkt_alt, "path-wkt-alt", "Zero or more alternate paths to serve WKT requests from.")

	fs.IntVar(&navplace_max_features, "navplace-max-features", 10, "The maximum number of WOF IDs allowed in a NavPlace request.")

	fs.BoolVar(&enable_cors, "enable-cors", false, "Enable CORS support.")
	fs.Var(&cors_allowed_origins, "cors-allowed-origin", "Zero or more allowed origins for CORS requests.")

	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "A simple HTTP server-based interface for serving different machine-reabable representations (derivatives) of Who's On First documents.\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s[options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
