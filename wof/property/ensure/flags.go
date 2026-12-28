package ensure

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// iterator_uri is the value of the -iterator-uri flag.
var iterator_uri string

// exporter_uri is the value of the -exporter-uri flag.
var exporter_uri string

// writer_uri is the value of the -writer-uri flag.
var writer_uri string

// verbose is the value of the -verbose flag.
var verbose bool

// str_properties holds the values of the -string-property flags.
var str_properties multi.KeyValueString

// str_properties_from is the value of the -string-property-from flag.
var str_properties_from string

// int_properties holds the values of the -int-property flags.
var int_properties multi.KeyValueInt64

// int_properties_from is the value of the -int-property-from flag.
var int_properties_from string

// float_properties holds the values of the -float-property flags.
var float_properties multi.KeyValueFloat64

// float_properties_from is the value of the -float-property-from flag.
var float_properties_from string

// bool_properties holds the values of the -boolean-property flags.
var bool_properties multi.KeyValueBool

// bool_properties_from is the value of the -bool-property-from flag.
var bool_properties_from string

// geom_property is the value of the -geometry-property flag.
var geom_property multi.KeyValueStringFlag

// if_missing is the value of the -if-missing flag.
var if_missing bool

// reader_uri is the value of the -reader-uri flag.
var reader_uri string

// access_token_uri is the value of the -gh-access-token-uri flag.
var access_token_uri string

// pr_owner is the value of the -gh-pr-owner flag.
var pr_owner string

// gh_fork is the value of the -gh-fork flag.
var gh_fork bool

// DefaultFlagSet returns the flag.FlagSet for the "ensure-property" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("ensure")

	fs.StringVar(&iterator_uri, "iterator-uri", "repo://", "A valid whosonfirst/go-whosonfirst-iterate/v3.Iterator URI.")
	fs.StringVar(&exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst-export/v3.Exporter URI.")
	fs.StringVar(&writer_uri, "writer-uri", "null://", "A valid whosonfirst/go-writer/v3.Writer URI. \"wof-pr://\" opens a pull request.")
	fs.StringVar(&reader_uri, "reader-uri", "", "An optional whosonfirst/go-reader URI. If set, records are named by ID or URI and read with this instead of -iterator-uri. \"wof-findingaid://\" reads from whosonfirst-data.")
	wof_writer.AddPullRequestFlags(fs, &access_token_uri, &pr_owner, &gh_fork)
	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging")

	fs.Var(&str_properties, "string-property", "One or more {KEY}={VALUE} flag where {KEY} is a valid tidwall/gjson path and {VALUE} is a string value.")
	fs.StringVar(&str_properties_from, "string-property-from", "", "A valid tidwall/gjson path used to erive the value of the -string-property from a property in the same document.")

	fs.Var(&int_properties, "int-property", "One or more {KEY}={VALUE} flag where {KEY} is a valid tidwall/gjson path and {VALUE} is a int(64) value.")
	fs.StringVar(&int_properties_from, "int-property-from", "", "A valid tidwall/gjson path used to erive the value of the -int-property from a property in the same document.")

	fs.Var(&float_properties, "float-property", "One or more {KEY}={VALUE} flags where {KEY} is a valid tidwall/gjson path and {VALUE} is a float(64) value.")
	fs.StringVar(&float_properties_from, "float-property-from", "", "A valid tidwall/gjson path used to erive the value of the -float-property from a property in the same document.")

	fs.Var(&bool_properties, "boolean-property", "One or more {KEY}={VALUE} flags where {KEY} is a valid tidwall/gjson path and {VALUE} is a boolean value.")
	fs.StringVar(&bool_properties_from, "bool-property-from", "", "A valid tidwall/gjson path used to erive the value of the -bool-property from a property in the same document.")
	fs.Var(&geom_property, "geometry-property", "A {KEY}={VALUE} flag indicating the source of the geometry data to assign. Valid options are: wkt={VALID_WKT_GEOMETRY}, geojson={VALID_GEOJSON_GEOMETRY}, file={PATH_TO_GEOJSON_FEATURE}.")

	fs.BoolVar(&if_missing, "if-missing", false, "Only assign property value if the property key is not set.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Ensure typed values for one or more Who's On First records.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
