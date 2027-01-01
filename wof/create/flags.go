package create

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy/strategy"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
)

// name is the value of the -name flag.
var name string

// placetype is the value of the -placetype flag.
var placetype string

// repo is the value of the -repo flag.
var repo string

// country is the value of the -country flag.
var country string

// parent_id is the value of the -parent-id flag.
var parent_id int64

// parent_reader_uri is the value of the -parent-reader flag.
var parent_reader_uri string

// spatial_database_uri is the value of the -spatial-database-uri flag.
var spatial_database_uri string

// strategy_uri is the value of the -strategy flag.
var strategy_uri string

// new_id is the value of the -id flag.
var new_id int64

// latitude is the value of the -latitude flag.
var latitude float64

// longitude is the value of the -longitude flag.
var longitude float64

// src_geom is the value of the -src-geom flag.
var src_geom string

// geometry_path is the value of the -geometry flag.
var geometry_path string

// geometry_format is the value of the -geometry-format flag.
var geometry_format string

// inception is the value of the -inception flag.
var inception string

// cessation is the value of the -cessation flag.
var cessation string

// is_current is the value of the -is-current flag.
var is_current int64

// writer_uri is the value of the -writer-uri flag.
var writer_uri string

// exporter_uri is the value of the -exporter-uri flag.
var exporter_uri string

// non_interactive is the value of the -non-interactive flag.
var non_interactive bool

// str_properties holds the values of the -string-property flags.
var str_properties multi.KeyValueString

// int_properties holds the values of the -int-property flags.
var int_properties multi.KeyValueInt64

// float_properties holds the values of the -float-property flags.
var float_properties multi.KeyValueFloat64

// access_token_uri is the value of the -gh-access-token-uri flag.
var access_token_uri string

// pr_owner is the value of the -gh-pr-owner flag.
var pr_owner string

// gh_fork is the value of the -gh-fork flag.
var gh_fork bool

// DefaultFlagSet returns the flag.FlagSet for the "create" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("create")

	fs.StringVar(&name, "name", "", "The wof:name value for the new record.")
	fs.StringVar(&placetype, "placetype", "", "The wof:placetype value for the new record.")
	fs.StringVar(&repo, "repo", "", "The wof:repo value for the new record. If empty, defaults to the directory name of -writer-uri when using repo://.")
	fs.StringVar(&country, "country", "", "An optional wof:country code for the new record (inherited from parent if -parent-id > 0).")
	fs.Int64Var(&parent_id, "parent-id", -1, "An optional wof:parent_id for the new record.")
	fs.StringVar(&parent_reader_uri, "parent-reader", "", "An optional whosonfirst/go-reader/v2.Reader URI used to inherit wof:hierarchy and wof:country when -parent-id > 0.")

	schemes := strategy.StrategySchemes()
	joined_schemes := strings.Join(schemes, ", ")
	strategy_desc := fmt.Sprintf("A hierarchy strategy URI used with -spatial-database-uri. Valid schemes are: %s", joined_schemes)

	fs.StringVar(&spatial_database_uri, "spatial-database-uri", "", "An optional whosonfirst/go-whosonfirst/v5/spatial/database URI used to resolve wof:parent_id, wof:hierarchy and wof:country from the record's geometry.")
	fs.StringVar(&strategy_uri, "strategy", strategy.DefaultStrategyURI, strategy_desc)
	fs.Int64Var(&new_id, "id", 0, "An optional explicit wof:id for the new record (otherwise assigned during export).")
	fs.Float64Var(&latitude, "latitude", 0.0, "The latitude for the stub Point geometry.")
	fs.Float64Var(&longitude, "longitude", 0.0, "The longitude for the stub Point geometry.")
	fs.StringVar(&geometry_path, "geometry", "", "An optional path to a file containing a geometry, or \"-\" to read from STDIN. Overrides -latitude and -longitude.")
	fs.StringVar(&geometry_format, "geometry-format", "geojson", "The format of -geometry input. Valid values are: geojson, wkb, wkt.")
	fs.StringVar(&src_geom, "src-geom", "unknown", "The src:geom value for the new record.")
	fs.StringVar(&inception, "inception", "", "The edtf:inception value for the new record (defaults to \"\" for unknown).")
	fs.StringVar(&cessation, "cessation", "..", "The edtf:cessation value for the new record (defaults to \"..\" for ongoing).")
	fs.Int64Var(&is_current, "is-current", 1, "The mz:is_current value for the new record (defaults to 1 for current).")
	fs.StringVar(&writer_uri, "writer-uri", "stdout://", "A valid whosonfirst/go-writer/v3.Writer URI. \"wof-pr://\" opens a pull request.")
	fs.StringVar(&exporter_uri, "exporter-uri", "whosonfirst://", "A valid whosonfirst/go-whosonfirst/v5/export.Exporter URI.")
	fs.BoolVar(&non_interactive, "non-interactive", false, "Fail instead of prompting when required properties are missing.")

	fs.Var(&str_properties, "string-property", "One or more {KEY}={VALUE} string properties to assign to the new record.")
	fs.Var(&int_properties, "int-property", "One or more {KEY}={VALUE} int64 properties to assign to the new record.")
	fs.Var(&float_properties, "float-property", "One or more {KEY}={VALUE} float64 properties to assign to the new record.")

	wof_writer.AddPullRequestFlags(fs, &access_token_uri, &pr_owner, &gh_fork)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Create a new stub Who's On First record interactively (with flag overrides).\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t%s create [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n")
		fs.PrintDefaults()
	}

	return fs
}
