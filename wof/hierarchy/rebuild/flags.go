package rebuild

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
)

// iterator_uri is the value of the -iterator-uri flag.
var iterator_uri string

// exporter_uri is the value of the -exporter-uri flag.
var exporter_uri string

// writer_uri is the value of the -writer-uri flag.
var writer_uri string

// parent_reader_uri is the value of the -parent-reader-uri flag.
var parent_reader_uri string

// verbose is the value of the -verbose flag.
var verbose bool

// parent_ids holds the values of the -parent-id flags.
var parent_ids multi.MultiInt64

// DefaultFlagSet returns the flag.FlagSet for the "rebuild-hierarchy" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("remove")

	fs.StringVar(&iterator_uri, "iterator-uri", "repo://", "A valid whosonfirst/go-whosonfirst-iterate/v3.Iterator URI.")
	fs.StringVar(&exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst-export/v3.Exporter URI.")
	fs.StringVar(&writer_uri, "writer-uri", "null://", "A valid whosonfirst/go-writer/v3.Writer URI.")
	fs.StringVar(&parent_reader_uri, "parent-reader-uri", "https://data.whosonfirst.org", "A valid whosonfirst/go-reader/v2.Reader URI.")
	fs.Var(&parent_ids, "parent-id", "One or more explicit parent IDs to use for deriving hierarchies. The default is to use each record's wof:parent_id value.")
	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Rebuild the wof:hierarchy property one or more Who's On First records.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
