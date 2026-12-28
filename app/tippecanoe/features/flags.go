package features

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	iterwriter_app "github.com/whosonfirst/go-whosonfirst/v5/app/iterate/writer"
	"github.com/whosonfirst/go-writer/v3"
)

// default_writer_uri writes line-separated GeoJSON to STDOUT, which tippecanoe can read in parallel.
const default_writer_uri = "jsonl://?writer=stdout://"

var writer_uri string
var as_spr bool
var require_polygons bool
var spr_properties multi.MultiCSVString

// source_opts holds the values of the iterator, Git and query flags.
var source_opts *iterwriter_app.SourceOptions

// DefaultFlagSet returns the flag.FlagSet for the application. Calling it resets the values of any
// previously parsed flags.
func DefaultFlagSet() *flag.FlagSet {

	// Repeatable flags append to their values so they need to be reset explicitly
	source_opts = &iterwriter_app.SourceOptions{}
	spr_properties = nil

	fs := flagset.NewFlagSet("features")
	source_opts.AppendFlags(fs)

	// Unlike "wof iter-writer", alternate geometries are excluded by default
	source_opts.IncludeAltGeoms = false
	fs.Lookup("include-alt-geoms").DefValue = "false"

	writer_schemes := strings.Join(writer.Schemes(), ", ")

	fs.StringVar(&writer_uri, "writer-uri", default_writer_uri, "A valid whosonfirst/go-writer/v3.Writer URI. Available options are: "+writer_schemes)
	fs.BoolVar(&as_spr, "as-spr", true, "Replace Feature properties with the Who's On First Standard Places Result (SPR) derived from that feature.")
	fs.BoolVar(&require_polygons, "require-polygons", false, "Require that geometry type be 'Polygon' or 'MultiPolygon' to be included in output.")
	fs.Var(&spr_properties, "spr-append-property", "Zero or more properties in a given feature to append to SPR output.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Write Who's On First records as input for tippecanoe.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	return fs
}
