package supersede

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
)

// superseded_by_id is the value of the -superseded-by-id flag; -1 means none.
var superseded_by_id int64

// superseded_by_reader_uri is the value of the -superseded-by-reader-uri flag.
var superseded_by_reader_uri string

// superseded_by_writer_uri is the value of the -superseded-by-writer-uri flag.
var superseded_by_writer_uri string

// DefaultFlagSet returns the flag.FlagSet for the "deprecate" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("deprecated")

	fs.Int64Var(&superseded_by_id, "superseded-by-id", -1, "The ID to supersede each record with. If `-1` then this flag will be ignored.")

	fs.StringVar(&superseded_by_reader_uri, "superseded-by-reader-uri", "", "A valid whosonfirst/go-reader URI used to load records that are doing the superseding. Required if -superseded-by-id is not `-1`.")
	fs.StringVar(&superseded_by_writer_uri, "superseded-by-writer-uri", "", "A valid whosonfirst/go-writer URI used to update records that are doing the superseding. Required if -superseded-by-id is not `-1`.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Deprecate one or more Who's On First records.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options] path(N) path(N)\n", os.Args[0])
		fs.PrintDefaults()
	}

	return fs
}
