package pip

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy/strategy"
)

// spatial_database_uri is the value of the -spatial-database-uri flag.
var spatial_database_uri string

// strategy_uri is the value of the -strategy flag.
var strategy_uri string

// latitude is the value of the -latitude flag.
var latitude float64

// longitude is the value of the -longitude flag.
var longitude float64

// placetype is the value of the -placetype flag.
var placetype string

// is_current holds the values of the -is-current flags.
var is_current multi.MultiInt64

// is_ceased holds the values of the -is-ceased flags.
var is_ceased multi.MultiInt64

// is_deprecated holds the values of the -is-deprecated flags.
var is_deprecated multi.MultiInt64

// is_superseded holds the values of the -is-superseded flags.
var is_superseded multi.MultiInt64

// is_superseding holds the values of the -is-superseding flags.
var is_superseding multi.MultiInt64

// verbose is the value of the -verbose flag.
var verbose bool

// DefaultFlagSet returns the flag.FlagSet for the "pip" command.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("pip")

	available_databases := database.Schemes()
	database_desc := fmt.Sprintf("A valid whosonfirst/go-whosonfirst-spatial/database URI. Options are: %s", available_databases)
	fs.StringVar(&spatial_database_uri, "spatial-database-uri", "rtree://", database_desc)

	schemes := strategy.StrategySchemes()
	joined_schemes := strings.Join(schemes, ", ")
	strategy_desc := fmt.Sprintf("A hierarchy strategy URI, used to choose the parent and hierarchies of the point. Valid schemes are: %s", joined_schemes)
	fs.StringVar(&strategy_uri, "strategy", strategy.DefaultStrategyURI, strategy_desc)

	fs.Float64Var(&latitude, "latitude", 0.0, "A valid latitude.")
	fs.Float64Var(&longitude, "longitude", 0.0, "A valid longitude.")
	fs.StringVar(&placetype, "placetype", "venue", "The \"wof:placetype\" to assume for the query point when resolving its parent and hierarchy.")

	fs.Var(&is_current, "is-current", "One or more existential flags (-1, 0, 1) to filter results by. If not set, records which are not current are excluded.")
	fs.Var(&is_ceased, "is-ceased", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.Var(&is_deprecated, "is-deprecated", "One or more existential flags (-1, 0, 1) to filter results by. If not set, deprecated records are excluded.")
	fs.Var(&is_superseded, "is-superseded", "One or more existential flags (-1, 0, 1) to filter results by. If not set, superseded records are excluded.")
	fs.Var(&is_superseding, "is-superseding", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Perform a point-in-polygon operation for a latitude/longitude coordinate and emit wof:parent_id, wof:hierarchy, and wof:country as JSON.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s pip [options]\n", os.Args[0])
		fs.PrintDefaults()
	}

	return fs
}
