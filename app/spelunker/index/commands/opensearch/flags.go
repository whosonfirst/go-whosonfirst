package opensearch

import (
	"flag"
	"fmt"
	"strings"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
)

// client_uri is the value of the -client-uri flag, used as both the writer URI and the OpenSearch client URI.
var client_uri string

// iterator_uri is the value of the -iterator-uri flag.
var iterator_uri string

// forgiving is the value of the -forgiving flag.
var forgiving bool

// verbose is the value of the -verbose flag.
var verbose bool

// create_index is the value of the -create-index flag.
var create_index bool

// DefaultFlagSet returns a new flag set defining the flags used by the "opensearch" indexing command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("index")

	valid_schemes := strings.Join(iterate.IteratorSchemes(), ",")
	iterator_desc := fmt.Sprintf("A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI. Supported iterator URI schemes are: %s", valid_schemes)

	fs.StringVar(&iterator_uri, "iterator-uri", "repo://", iterator_desc)

	fs.BoolVar(&forgiving, "forgiving", true, "Be \"forgiving\" of failed writes, logging the issue(s) but not triggering errors")
	fs.BoolVar(&create_index, "create-index", false, "Create a new OpenSearch index before indexing records.")

	fs.StringVar(&client_uri, "client-uri", "", "A valid whosonfirst/go-whosonfirst-database/opensearch/client URI in the form of \"opensearch://{OPENSEARCH_HOST}:{OPENSEARCH_PORT}/{OPENSEARCH_INDEX}?{QUERY_PARAMETERS}\".")

	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging")
	return fs
}
