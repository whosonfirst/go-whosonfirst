package index

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
)

// iterator_uri is the value of the -iterator-uri flag.
var iterator_uri string

// db_uri is the value of the -database-uri flag.
var db_uri string

// all is the value of the -all flag: index all tables.
var all bool

// ancestors is the value of the -ancestors flag: index the ancestors table.
var ancestors bool

// concordances is the value of the -concordances flag: index the concordances table.
var concordances bool

// geojson is the value of the -geojson flag: index the geojson table.
var geojson bool

// spelunker is the value of the -spelunker flag: index the spelunker table.
var spelunker bool

// geometries is the value of the -geometries flag: index the geometries table.
var geometries bool

// names is the value of the -names flag: index the names table.
var names bool

// rtree is the value of the -rtree flag: index the rtree table.
var rtree bool

// properties is the value of the -properties flag: index the properties table.
var properties bool

// search is the value of the -search flag: index the search table.
var search bool

// spr is the value of the -spr flag: index the spr table.
var spr bool

// supersedes is the value of the -supersedes flag: index the supersedes table.
var supersedes bool

// spatial_tables is the value of the -spatial-tables flag: index the tables needed for spatial queries.
var spatial_tables bool

// spelunker_tables is the value of the -spelunker-tables flag: index the tables needed by the Spelunker.
var spelunker_tables bool

// optimize is the value of the -optimize flag.
var optimize bool

// strict_alt_files is the value of the -strict-alt-files flag.
var strict_alt_files bool

// index_alt holds the values of the -index-alt flag: tables in which alt geometry files are indexed.
var index_alt multi.MultiString

// index_relations is the value of the -index-relations flag.
var index_relations bool

// relations_uri is the value of the -index-relations-reader-uri flag.
var relations_uri string

// procs is the value of the -processes flag.
var procs int

// verbose is the value of the -verbose flag.
var verbose bool

// DefaultFlagSet returns a new flag set defining the flags used by the "index" application.
func DefaultFlagSet() *flag.FlagSet {

	fs := flagset.NewFlagSet("index")

	valid_schemes := strings.Join(iterate.IteratorSchemes(), ",")
	iterator_desc := fmt.Sprintf("A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI. Supported iterator URI schemes are: %s", valid_schemes)

	fs.StringVar(&iterator_uri, "iterator-uri", "repo://", iterator_desc)

	fs.StringVar(&db_uri, "database-uri", "", "A URI in the form of 'sql://{DATABASE_SQL_ENGINE}?dsn={DATABASE_SQL_DSN}'. For example: sql://sqlite?dsn=test.db")

	fs.BoolVar(&all, "all", false, "Index all tables (except the 'search' and 'geometries' tables which you need to specify explicitly)")
	fs.BoolVar(&ancestors, "ancestors", false, "Index the 'ancestors' tables")
	fs.BoolVar(&concordances, "concordances", false, "Index the 'concordances' tables")
	fs.BoolVar(&geojson, "geojson", false, "Index the 'geojson' table")
	fs.BoolVar(&spelunker, "spelunker", false, "Index the 'spelunker' table")
	fs.BoolVar(&geometries, "geometries", false, "Index the 'geometries' table (requires that libspatialite already be installed if using SQLite)")
	fs.BoolVar(&names, "names", false, "Index the 'names' table")
	fs.BoolVar(&rtree, "rtree", false, "Index the 'rtree' table")
	fs.BoolVar(&properties, "properties", false, "Index the 'properties' table")
	fs.BoolVar(&search, "search", false, "Index the 'search' table. If using the SQLite FTS5 full-text indexer requires the `fts5` build tag.")
	fs.BoolVar(&spr, "spr", false, "Index the 'spr' table")
	fs.BoolVar(&supersedes, "supersedes", false, "Index the 'supersedes' table")

	fs.BoolVar(&spatial_tables, "spatial-tables", false, "If true then index the necessary tables for use with the whosonfirst/go-whosonfirst-spatial-sqlite package.")
	fs.BoolVar(&spelunker_tables, "spelunker-tables", false, "If true then index the necessary tables for use with the whosonfirst/go-whosonfirst-spelunker packages")

	fs.BoolVar(&optimize, "optimize", true, "Attempt to optimize the database before closing connection")

	fs.Var(&index_alt, "index-alt", "Zero or more table names where alt geometry files should be indexed.")
	fs.BoolVar(&strict_alt_files, "strict-alt-files", true, "Be strict when indexing alt geometries")

	fs.BoolVar(&index_relations, "index-relations", false, "Index the records related to a feature, specifically wof:belongsto, wof:depicts and wof:involves. Alt files for relations are not indexed at this time.")
	fs.StringVar(&relations_uri, "index-relations-reader-uri", "", "A valid go-reader.Reader URI from which to read data for a relations candidate.")

	fs.IntVar(&procs, "processes", (runtime.NumCPU() * 2), "The number of concurrent processes to index data with")

	fs.BoolVar(&verbose, "verbose", false, "Enable verbose (debug) logging")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Indexes Who's On First records in SQL tables.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options] path(N) path(N)\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	return fs
}
