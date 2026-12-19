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

var spatial_database_uri string
var strategy_uri string
var latitude float64
var longitude float64
var placetype string
var is_current multi.MultiInt64
var is_ceased multi.MultiInt64
var is_deprecated multi.MultiInt64
var is_superseded multi.MultiInt64
var is_superseding multi.MultiInt64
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

	fs.Var(&is_current, "is-current", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.Var(&is_ceased, "is-ceased", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.Var(&is_deprecated, "is-deprecated", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.Var(&is_superseded, "is-superseded", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.Var(&is_superseding, "is-superseding", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Perform a point-in-polygon operation for a latitude/longitude coordinate and emit wof:parent_id, wof:hierarchy, and wof:country as JSON.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s pip [options]\n", os.Args[0])
		fs.PrintDefaults()
	}

	return fs
}
