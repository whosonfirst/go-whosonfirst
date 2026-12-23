package prune

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
)

// database_uri is the value of the -database-uri flag.
var database_uri string

// all is the value of the -all flag: prune all tables.
var all bool

// ancestors is the value of the -ancestors flag: prune the ancestors table.
var ancestors bool

// concordances is the value of the -concordances flag: prune the concordances table.
var concordances bool

// geojson is the value of the -geojson flag: prune the geojson table.
var geojson bool

// spelunker is the value of the -spelunker flag: prune the spelunker table.
var spelunker bool

// geometries is the value of the -geometries flag: prune the geometries table.
var geometries bool

// names is the value of the -names flag: prune the names table.
var names bool

// rtree is the value of the -rtree flag: prune the rtree table.
var rtree bool

// properties is the value of the -properties flag: prune the properties table.
var properties bool

// search is the value of the -search flag: prune the search table.
var search bool

// spr is the value of the -spr flag: prune the spr table.
var spr bool

// supersedes is the value of the -supersedes flag: prune the supersedes table.
var supersedes bool

// spatial_tables is the value of the -spatial-tables flag: prune the tables used for spatial queries.
var spatial_tables bool

// spelunker_tables is the value of the -spelunker-tables flag: prune the tables used by the Spelunker.
var spelunker_tables bool

// verbose is the value of the -verbose flag.
var verbose bool

// DefaultFlagSet returns a new flag set defining the flags used by the "prune" application.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("index")

	fs.StringVar(&database_uri, "database-uri", "", "...")

	fs.BoolVar(&all, "all", false, "Index all tables (except the 'search' and 'geometries' tables which you need to specify explicitly)")
	fs.BoolVar(&ancestors, "ancestors", false, "Index the 'ancestors' tables")
	fs.BoolVar(&concordances, "concordances", false, "Index the 'concordances' tables")
	fs.BoolVar(&geojson, "geojson", false, "Index the 'geojson' table")
	fs.BoolVar(&spelunker, "spelunker", false, "Index the 'spelunker' table")
	fs.BoolVar(&geometries, "geometries", false, "Index the 'geometries' table (requires that libspatialite already be installed)")
	fs.BoolVar(&names, "names", false, "Index the 'names' table")
	fs.BoolVar(&rtree, "rtree", false, "Index the 'rtree' table")
	fs.BoolVar(&properties, "properties", false, "Index the 'properties' table")
	fs.BoolVar(&search, "search", false, "Index the 'search' table (using SQLite FTS5 full-text indexer)")
	fs.BoolVar(&spr, "spr", false, "Index the 'spr' table")
	fs.BoolVar(&supersedes, "supersedes", false, "Index the 'supersedes' table")

	fs.BoolVar(&spatial_tables, "spatial-tables", false, "If true then index the necessary tables for use with the whosonfirst/go-whosonfirst/v5/spatial/sqlite package.")
	fs.BoolVar(&spelunker_tables, "spelunker-tables", false, "If true then index the necessary tables for use with the whosonfirst/go-whosonfirst/v5/spelunker packages")

	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Prunes Who's On First records from SQL tables.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	return fs
}
