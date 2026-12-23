package server

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-reader/v2"
	iter_flags "github.com/whosonfirst/go-whosonfirst/v5/iterate/flags"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
)

// host is the value of the -host flag.
var host string

// port is the value of the -port flag.
var port int

// spatial_database_uri is the value of the -spatial-database-uri flag.
var spatial_database_uri string

// properties_reader_uri is the value of the -properties-reader-uri flag.
var properties_reader_uri string

// is_wof is the value behind RunOptions.IsWhosOnFirst. DefaultFlagSet registers it as the -is-wof flag.
var is_wof bool

// enable_custom_placetypes is the value of the -enable-custom-placetypes flag.
var enable_custom_placetypes bool

// custom_placetypes is the value of the -custom-placetypes flag.
var custom_placetypes string

// iterator_uris holds the values of the -iterator-uri flag.
var iterator_uris iter_flags.MultiCSVIteratorURIFlag

// DefaultFlagSet returns a new flag set defining the flags used by the gRPC spatial server. The returned error is always nil.
func DefaultFlagSet() (*flag.FlagSet, error) {

	fs := flagset.NewFlagSet("server")

	fs.StringVar(&host, "host", "localhost", "The host to listen for requests on")
	fs.IntVar(&port, "port", 8082, "The port to listen for requests on")

	available_databases := database.Schemes()
	desc_databases := fmt.Sprintf("A valid whosonfirst/go-whosonfirst/v5/spatial/data.SpatialDatabase URI. options are: %s", available_databases)

	fs.StringVar(&spatial_database_uri, "spatial-database-uri", "rtree://", desc_databases)

	available_readers := reader.ReaderSchemes()
	desc_readers := fmt.Sprintf("A valid whosonfirst/go-reader.Reader URI. Available options are: %s", available_readers)

	fs.StringVar(&properties_reader_uri, "properties-reader-uri", "", fmt.Sprintf("%s. If the value is {spatial-database-uri} then the value of the '-spatial-database-uri' implements the reader.Reader interface and will be used.", desc_readers))

	fs.BoolVar(&is_wof, "is-wof", true, "Input data is WOF-flavoured GeoJSON. (Pass a value of '0' or 'false' if you need to index non-WOF documents.")

	fs.BoolVar(&enable_custom_placetypes, "enable-custom-placetypes", false, "Enable wof:placetype values that are not explicitly defined in the whosonfirst/go-whosonfirst-placetypes repository.")

	fs.StringVar(&custom_placetypes, "custom-placetypes", "", "A JSON-encoded string containing custom placetypes defined using the syntax described in the whosonfirst/go-whosonfirst-placetypes repository.")

	// Indexing flags

	desc_iter := iter_flags.IteratorURIFlagDescription()
	desc_iter = fmt.Sprintf("Zero or more URIs denoting data sources to use for indexing the spatial database at startup. %s", desc_iter)
	fs.Var(&iterator_uris, "iterator-uri", desc_iter)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Configures and runs the spatial gRPC service.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	return fs, nil
}
