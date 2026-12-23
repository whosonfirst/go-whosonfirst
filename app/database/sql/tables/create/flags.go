package create

import (
	"flag"
	"fmt"
	"os"

	"github.com/sfomuseum/go-flags/flagset"
)

// iterator_uri is not registered as a flag or used by this package.
var iterator_uri string

// database_uri is the value of the -database-uri flag.
var database_uri string

// all is the value of the -all flag: create all tables.
var all bool

// ancestors is the value of the -ancestors flag: create the ancestors table.
var ancestors bool

// concordances is the value of the -concordances flag: create the concordances table.
var concordances bool

// geojson is the value of the -geojson flag: create the geojson table.
var geojson bool

// spelunker is the value of the -spelunker flag: create the spelunker table.
var spelunker bool

// geometries is the value of the -geometries flag: create the geometries table.
var geometries bool

// names is the value of the -names flag: create the names table.
var names bool

// rtree is the value of the -rtree flag: create the rtree table.
var rtree bool

// properties is the value of the -properties flag: create the properties table.
var properties bool

// search is the value of the -search flag: create the search table.
var search bool

// spr is the value of the -spr flag: create the spr table.
var spr bool

// supersedes is the value of the -supersedes flag: create the supersedes table.
var supersedes bool

// spatial_tables is the value of the -spatial-tables flag: create the tables needed for spatial queries.
var spatial_tables bool

// spelunker_tables is the value of the -spelunker-tables flag: create the tables needed by the Spelunker.
var spelunker_tables bool

// verbose is the value of the -verbose flag.
var verbose bool

// DefaultFlagSet returns a new flag set defining the flags used by the "create" application.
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

	fs.BoolVar(&spatial_tables, "spatial-tables", false, "If true then index the necessary tables for use with the whosonfirst/go-whosonfirst-spatial-sqlite package.")
	fs.BoolVar(&spelunker_tables, "spelunker-tables", false, "If true then index the necessary tables for use with the whosonfirst/go-whosonfirst-spelunker packages")

	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Creates SQL tables for Who's On First records.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	return fs
}
