package client

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
)

// host is the value of the -host flag.
var host string

// port is the value of the -port flag.
var port int

// latitude is the value of the -latitude flag.
var latitude float64

// longitude is the value of the -longitude flag.
var longitude float64

// geometries is the value of the -geometries flag.
var geometries string

// inception is the value of the -inception flag.
var inception string

// cessation is the value of the -cessation flag.
var cessation string

// props holds the values of the -property flag.
var props multi.MultiString

// placetypes holds the values of the -placetype flag.
var placetypes multi.MultiString

// alt_geoms holds the values of the -alternate-geometry flag.
var alt_geoms multi.MultiString

// is_current holds the values of the -is-current flag.
var is_current multi.MultiInt64

// is_ceased holds the values of the -is-ceased flag.
var is_ceased multi.MultiInt64

// is_deprecated holds the values of the -is-deprecated flag.
var is_deprecated multi.MultiInt64

// is_superseded holds the values of the -is-superseded flag.
var is_superseded multi.MultiInt64

// is_superseding holds the values of the -is-superseding flag.
var is_superseding multi.MultiInt64

// sort_uris holds the values of the -sort-uri flag.
var sort_uris multi.MultiString

// stdout is the value of the -stdout flag.
var stdout bool

// null is the value of the -null flag.
var null bool

// DefaultFlagSet returns a new flag set defining the flags used by the gRPC spatial client. The returned error is always nil.
func DefaultFlagSet() (*flag.FlagSet, error) {

	fs := flagset.NewFlagSet("client")

	fs.StringVar(&host, "host", "localhost", "The host of the gRPC server to connect to.")
	fs.IntVar(&port, "port", 8082, "The port of the gRPC server to connect to.")

	fs.BoolVar(&stdout, "stdout", true, "Emit results to STDOUT")
	fs.BoolVar(&null, "null", false, "Emit results to /dev/null")

	// query flags

	fs.Float64Var(&latitude, "latitude", 0.0, "A valid latitude.")
	fs.Float64Var(&longitude, "longitude", 0.0, "A valid longitude.")

	fs.StringVar(&geometries, "geometries", "all", "Valid options are: all, alt, default.")

	fs.StringVar(&inception, "inception", "", "A valid EDTF date string.")
	fs.StringVar(&cessation, "cessation", "", "A valid EDTF date string.")

	fs.Var(&props, "property", "One or more Who's On First properties to append to each result.")
	fs.Var(&placetypes, "placetype", "One or more place types to filter results by.")

	fs.Var(&alt_geoms, "alternate-geometry", "One or more alternate geometry labels (wof:alt_label) values to filter results by.")

	fs.Var(&is_current, "is-current", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.Var(&is_ceased, "is-ceased", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.Var(&is_deprecated, "is-deprecated", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.Var(&is_superseded, "is-superseded", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.Var(&is_superseding, "is-superseding", "One or more existential flags (-1, 0, 1) to filter results by.")

	fs.Var(&sort_uris, "sort-uri", "Zero or more whosonfirst/go-whosonfirst-spr/sort URIs.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Runs the command-line client for the spatial gRPC service.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	return fs, nil
}
