package edit

import (
	"flag"
	"fmt"
	"os"

	"github.com/aaronland/go-http/v5/maps"
	"github.com/sfomuseum/go-flags/flagset"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// reader_uri is the value of the -reader-uri flag.
var reader_uri string

// writer_uri is the value of the -writer-uri flag.
var writer_uri string

// access_token_uri is the value of the -gh-access-token-uri flag.
var access_token_uri string

// pr_owner is the value of the -gh-pr-owner flag.
var pr_owner string

// gh_fork is the value of the -gh-fork flag.
var gh_fork bool

// ensure_rel_path is the value of the -ensure-relative-path flag.
var ensure_rel_path bool

// verbose is the value of the -verbose flag.
var verbose bool

// map_provider is the value of the -map-provider flag.
var map_provider string

// map_tile_uri is the value of the -map-tile-uri flag.
var map_tile_uri string

// protomaps_theme is the value of the -protomaps-theme flag.
var protomaps_theme string

// protomaps_max_data_zoom is the value of the -protomaps-max-data-zoom flag.
var protomaps_max_data_zoom int

// DefaultFlagSet returns the flag.FlagSet for the "edit" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("edit")

	fs.StringVar(&reader_uri, "reader-uri", "", "An optional whosonfirst/go-reader/v2.Reader URI used to read WOF records from alternate sources. If defined then the -writer-uri flag must also be populated.")
	fs.StringVar(&writer_uri, "writer-uri", "", "An optional whosonfirst/go-writer/v3.Writer URI used to write records to alternate sources. If defined then the -reader-uri flag must also be populated.")

	fs.BoolVar(&ensure_rel_path, "ensure-relative-path", false, "Boolean flag signaling that each URI should be expanded to its fully-quality WOF-style relative path. This flag is only processed if the -reader-uri flag is not-empty.")

	fs.StringVar(&map_provider, "map-provider", "leaflet", "Valid options are: leaflet, protomaps")
	fs.StringVar(&map_tile_uri, "map-tile-uri", maps.LEAFLET_OSM_TILE_URL, "A valid Leaflet tile layer URI. See documentation for special-case (interpolated tile) URIs.")
	fs.StringVar(&protomaps_theme, "protomaps-theme", "light", "A valid Protomaps theme label.")
	fs.IntVar(&protomaps_max_data_zoom, "protomaps-max-data-zoom", 15, "The maximum zoom (tile) level for data in a PMTiles database. Necessary for \"over-zooming\".")

	wof_writer.AddPullRequestFlags(fs, &access_token_uri, &pr_owner, &gh_fork)
	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Launch a local web server running on a random port hosting a web application for editing one or more Who's On First records.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s path(N) path(N)\n", os.Args[0])
		fs.PrintDefaults()
	}

	return fs
}
