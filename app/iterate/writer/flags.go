package writer

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
)

// writer_uris holds the values of the -writer-uri flag.
var writer_uris multi.MultiCSVString

// iterator_uri is the value of the -iterator-uri flag.
var iterator_uri string

// forgiving is the value of the -forgiving flag.
var forgiving bool

// verbose is the value of the -verbose flag.
var verbose bool

// DefaultFlagSet returns a new flag set defining the flags used by the iterwriter application.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("es")

	fs.Var(&writer_uris, "writer-uri", "One or more valid whosonfirst/go-writer/v4 URIs, each encoded as a gocloud.dev/runtimevar URI.")
	fs.StringVar(&iterator_uri, "iterator-uri", "repo://", "A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI.")
	fs.BoolVar(&forgiving, "forgiving", false, "Be \"forgiving\" of failed writes, logging the issue(s) but not triggering errors")
	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Sends iterated records to a writer.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	return fs
}
